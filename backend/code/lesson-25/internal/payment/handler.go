package payment

import (
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"

	"shopapi/internal/auth"
	"shopapi/internal/httpx"
	"shopapi/internal/platform/metrics"
)

type Handler struct {
	svc  *Service
	auth *auth.Service
}

func NewHandler(svc *Service, authService *auth.Service) *Handler {
	return &Handler{svc: svc, auth: authService}
}

type payResponse struct {
	PaymentURL  string `json:"payment_url"`
	TranID      string `json:"tran_id"`
	AmountPaisa int64  `json:"amount_paisa"`
}

// pay: POST /api/v1/orders/{id}/pay
// The app opens payment_url in the browser; the customer pays there.
func (h *Handler) pay(w http.ResponseWriter, r *http.Request) {
	id, ok := httpx.PathID(w, r)
	if !ok {
		return
	}
	c, _ := auth.ClaimsFrom(r.Context())
	p, pageURL, err := h.svc.Start(r.Context(), c.UserID, id)
	switch {
	case errors.Is(err, ErrOrderNotFound):
		httpx.Error(w, http.StatusNotFound, err.Error())
	case errors.Is(err, ErrNotPending):
		httpx.Error(w, http.StatusConflict, err.Error())
	case errors.Is(err, ErrGateway):
		slog.Error("payment gateway", "err", err)
		httpx.Error(w, http.StatusBadGateway, "payment gateway unavailable, try again")
	case err != nil:
		httpx.ServerError(w, r, err)
	default:
		httpx.JSON(w, http.StatusCreated, payResponse{PaymentURL: pageURL, TranID: p.TranID, AmountPaisa: p.AmountPaisa})
	}
}

// ipn: POST /api/v1/payments/ipn, called by the gateway, not by a user:
// there is no login. Anyone on the internet can call this URL, so the
// signature is checked first, on the raw bytes, before anything else.
func (h *Handler) ipn(w http.ResponseWriter, r *http.Request) {
	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 64<<10))
	if err != nil {
		httpx.Error(w, http.StatusBadRequest, "cannot read body")
		return
	}
	if !h.svc.CheckSignature(body, r.Header.Get("X-Fakepay-Signature")) {
		slog.Warn("ipn with a bad signature", "remote", r.RemoteAddr)
		metrics.Payments.WithLabelValues("bad signature").Inc()
		httpx.Error(w, http.StatusUnauthorized, "invalid signature")
		return
	}
	var n IPN
	if err := json.Unmarshal(body, &n); err != nil {
		httpx.Error(w, http.StatusBadRequest, "invalid JSON body")
		return
	}

	result, err := h.svc.HandleIPN(r.Context(), n)
	switch {
	case errors.Is(err, ErrUnknownTran):
		httpx.Error(w, http.StatusNotFound, err.Error())
	case errors.Is(err, ErrNotConfirmed), errors.Is(err, ErrAmount):
		metrics.Payments.WithLabelValues("rejected").Inc()
		httpx.Error(w, http.StatusBadRequest, err.Error())
	case err != nil:
		httpx.ServerError(w, r, err) // 500: the gateway will send it again
	default:
		slog.Info("ipn handled", "tran_id", n.TranID, "result", result)
		metrics.Payments.WithLabelValues(result).Inc() // paid, failed, needs refund, already processed
		httpx.JSON(w, http.StatusOK, map[string]string{"status": result})
	}
}
