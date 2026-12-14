package fakepay

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"net/http"
	"strconv"
	"time"
)

// retries: a shop that is down or answers non-2xx gets the IPN again,
// up to 3 more times, waiting a little longer each time.
const retries = 3

// complete: POST /pay/{id}/complete?result=success|fail, what the Pay and
// Fail buttons send. Two knobs for testing the shop:
//
//	&repeat=2     send the same IPN twice (gateways do that)
//	&amount=100   pretend the customer paid only this many paisa
func (s *Server) complete(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	result := q.Get("result")
	if result != "success" && result != "fail" {
		fail(w, http.StatusBadRequest, "result must be success or fail")
		return
	}
	repeat, err := strconv.Atoi(q.Get("repeat"))
	if q.Get("repeat") == "" {
		repeat, err = 1, nil
	}
	if err != nil || repeat < 1 || repeat > 5 {
		fail(w, http.StatusBadRequest, "repeat must be 1 to 5")
		return
	}

	s.mu.Lock()
	ss, ok := s.sessions[r.PathValue("id")]
	if ok && ss.Status != "" {
		s.mu.Unlock()
		fail(w, http.StatusConflict, "this payment is already finished")
		return
	}
	if ok {
		ss.ValID = randomHex(8)
		ss.Status = "FAILED"
		if result == "success" {
			ss.Status = "VALID"
		}
		ss.PaidPaisa = ss.AmountPaisa
		if a, err := strconv.ParseInt(q.Get("amount"), 10, 64); err == nil {
			ss.PaidPaisa = a
		}
		s.byVal[ss.ValID] = ss
	}
	s.mu.Unlock() // not held while we call the shop: it calls /api/validate back
	if !ok {
		fail(w, http.StatusNotFound, "no such payment")
		return
	}

	body, _ := json.Marshal(IPN{TranID: ss.TranID, ValID: ss.ValID, AmountPaisa: ss.PaidPaisa, Status: ss.Status})
	for nth := 1; nth <= repeat; nth++ {
		s.sendIPN(ss.IPNURL, ss.TranID, body, nth)
	}

	// Send the browser back to the shop's website.
	to := ss.SuccessURL
	if ss.Status != "VALID" {
		to = ss.FailURL
	}
	http.Redirect(w, r, to, http.StatusSeeOther)
}

// sendIPN posts one signed IPN, again on failure.
func (s *Server) sendIPN(url, tranID string, body []byte, nth int) {
	for try := 1; try <= 1+retries; try++ {
		req, _ := http.NewRequest(http.MethodPost, url, bytes.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("X-Fakepay-Signature", sign(s.secret, body))
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			slog.Warn("ipn not delivered", "tran_id", tranID, "copy", nth, "try", try, "err", err)
		} else {
			resp.Body.Close()
			slog.Info("ipn sent", "tran_id", tranID, "copy", nth, "try", try, "status", resp.StatusCode)
			if resp.StatusCode < 300 {
				return
			}
		}
		if try <= retries {
			time.Sleep(time.Duration(try) * 500 * time.Millisecond)
		}
	}
	slog.Warn("ipn gave up", "tran_id", tranID, "copy", nth)
}

// validate: GET /api/validate?val_id=...&store_id=..., the shop asking
// "did this payment really happen, for how much?"
func (s *Server) validate(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	ss, ok := s.byVal[r.URL.Query().Get("val_id")]
	s.mu.Unlock()
	if !ok || ss.StoreID != r.URL.Query().Get("store_id") {
		slog.Info("validate", "val_id", r.URL.Query().Get("val_id"), "found", false)
		reply(w, http.StatusNotFound, IPN{Status: "INVALID"})
		return
	}
	slog.Info("validate", "val_id", ss.ValID, "found", true, "tran_id", ss.TranID)
	reply(w, http.StatusOK, IPN{TranID: ss.TranID, ValID: ss.ValID, AmountPaisa: ss.PaidPaisa, Status: ss.Status})
}
