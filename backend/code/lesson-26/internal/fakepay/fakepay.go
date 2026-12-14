// Package fakepay is a pretend payment gateway for development, shaped
// like the real ones (SSLCommerz and others):
//
//  1. the shop opens a session (POST /api/session) and gets a page URL,
//  2. the customer pays on that page (GET /pay/{id}, Pay or Fail),
//  3. the gateway tells the shop, server to server: the IPN (instant
//     payment notification), signed with the shared secret,
//  4. the shop asks the gateway to confirm (GET /api/validate).
//
// No real money, ever. Everything is kept in memory: a restart forgets it.
package fakepay

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"html/template"
	"io"
	"log/slog"
	"net/http"
	"sync"
)

// session is one payment the shop asked for.
type session struct {
	ID          string `json:"-"`
	StoreID     string `json:"store_id"`
	TranID      string `json:"tran_id"`
	AmountPaisa int64  `json:"amount_paisa"`
	IPNURL      string `json:"ipn_url"`
	SuccessURL  string `json:"success_url"`
	FailURL     string `json:"fail_url"`

	ValID     string `json:"-"` // made when the customer finishes
	Status    string `json:"-"` // VALID or FAILED, once finished
	PaidPaisa int64  `json:"-"` // what the customer really paid
}

// IPN is the message the gateway sends to the shop.
type IPN struct {
	TranID      string `json:"tran_id"`
	ValID       string `json:"val_id"`
	AmountPaisa int64  `json:"amount_paisa"`
	Status      string `json:"status"` // VALID or FAILED
}

type Server struct {
	storeID string
	secret  []byte
	baseURL string // where this gateway is reached, like http://localhost:8096

	mu       sync.Mutex
	sessions map[string]*session // by session id
	byVal    map[string]*session // by val_id
}

func New(storeID string, secret []byte, baseURL string) *Server {
	return &Server{storeID: storeID, secret: secret, baseURL: baseURL,
		sessions: map[string]*session{}, byVal: map[string]*session{}}
}

func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/session", s.newSession)
	mux.HandleFunc("GET /pay/{id}", s.page)
	mux.HandleFunc("POST /pay/{id}/complete", s.complete)
	mux.HandleFunc("GET /api/validate", s.validate)
	return mux
}

// sign is HMAC-SHA256 of the exact body bytes with the shared secret, as
// "sha256=<hex>". Only someone who knows the secret can make it.
func sign(secret, body []byte) string {
	mac := hmac.New(sha256.New, secret)
	mac.Write(body)
	return "sha256=" + hex.EncodeToString(mac.Sum(nil))
}

func randomHex(n int) string {
	b := make([]byte, n)
	rand.Read(b)
	return hex.EncodeToString(b)
}

func reply(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

func fail(w http.ResponseWriter, status int, msg string) {
	reply(w, status, map[string]string{"error": msg})
}

// newSession: POST /api/session, signed by the shop like an IPN.
func (s *Server) newSession(w http.ResponseWriter, r *http.Request) {
	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 64<<10))
	if err != nil {
		fail(w, http.StatusBadRequest, "cannot read body")
		return
	}
	if !hmac.Equal([]byte(r.Header.Get("X-Fakepay-Signature")), []byte(sign(s.secret, body))) {
		fail(w, http.StatusUnauthorized, "invalid signature")
		return
	}
	var ss session
	if err := json.Unmarshal(body, &ss); err != nil || ss.TranID == "" || ss.AmountPaisa < 1 || ss.IPNURL == "" {
		fail(w, http.StatusBadRequest, "send store_id, tran_id, amount_paisa, ipn_url, success_url, fail_url")
		return
	}
	if ss.StoreID != s.storeID {
		fail(w, http.StatusUnauthorized, "unknown store")
		return
	}
	ss.ID = randomHex(8)
	s.mu.Lock()
	s.sessions[ss.ID] = &ss
	s.mu.Unlock()
	slog.Info("session opened", "session_id", ss.ID, "tran_id", ss.TranID, "amount_paisa", ss.AmountPaisa)
	reply(w, http.StatusOK, map[string]string{"session_id": ss.ID, "gateway_url": s.baseURL + "/pay/" + ss.ID})
}

var pageHTML = template.Must(template.New("pay").Parse(`<!doctype html>
<html><head><meta charset="utf-8"><title>fakepay</title></head>
<body style="font-family: sans-serif; max-width: 26rem; margin: 3rem auto">
<h1>fakepay</h1>
<p>Shop: {{.StoreID}}<br>Payment: {{.TranID}}<br>Amount: {{.Taka}} taka</p>
<form method="post" action="/pay/{{.ID}}/complete?result=success"><button>Pay</button></form>
<form method="post" action="/pay/{{.ID}}/complete?result=fail"><button>Fail</button></form>
<p><small>Test gateway. No real money.</small></p>
</body></html>
`))

// page: GET /pay/{id}, what the customer's browser shows.
func (s *Server) page(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	ss, ok := s.sessions[r.PathValue("id")]
	s.mu.Unlock()
	if !ok {
		http.Error(w, "no such payment", http.StatusNotFound)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	pageHTML.Execute(w, map[string]any{"ID": ss.ID, "StoreID": ss.StoreID, "TranID": ss.TranID,
		"Taka": taka(ss.AmountPaisa)})
}

// taka shows paisa as taka: 1040000 -> 10400.00
func taka(paisa int64) string {
	return fmt.Sprintf("%d.%02d", paisa/100, paisa%100)
}
