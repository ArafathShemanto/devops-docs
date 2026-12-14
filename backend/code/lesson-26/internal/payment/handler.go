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
//
//	@Summary		Start paying an order
//	@Description	Open payment_url in the browser: the customer pays on the gateway's page.
//	@Tags			payments
//	@Produce		json
//	@Security		BearerAuth
//	@Param			id	path		int	true	"order id"
//	@Success		201	{object}	payResponse
//	@Failure		401	{object}	httpx.ErrorResponse	"login required, or the token expired"
//	@Failure		403	{object}	httpx.ErrorResponse	"needs order:own (customers)"
//	@Failure		404	{object}	httpx.ErrorResponse	"no such order, or not yours"
//	@Failure		409	{object}	httpx.ErrorResponse	"order is not waiting for payment"
//	@Failure		502	{object}	httpx.ErrorResponse	"payment gateway unavailable"
//	@Router			/orders/{id}/pay [post]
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
//
//	@Summary		Payment notice from the gateway (IPN)
//	@Description	Called by the gateway, not by people: no login. The signature over the raw body is checked first, then the shop asks the gateway itself.
//	@Tags			payments
//	@Accept			json
//	@Produce		json
//	@Param			X-Fakepay-Signature	header		string				true	"sha256=<HMAC-SHA256 of the raw body, hex>"
//	@Param			body				body		IPN					true	"what the gateway says happened"
//	@Success		200					{object}	map[string]string	"status: paid, failed, needs refund or already processed"
//	@Failure		400					{object}	httpx.ErrorResponse	"bad JSON, not confirmed by the gateway, or amount does not match"
//	@Failure		401					{object}	httpx.ErrorResponse	"invalid signature"
//	@Failure		404					{object}	httpx.ErrorResponse	"payment not found"
//	@Router			/payments/ipn [post]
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
