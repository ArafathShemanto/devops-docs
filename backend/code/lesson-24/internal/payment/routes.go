package payment

import (
	"net/http"

	"shopapi/internal/rbac"
)

func (h *Handler) Register(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/v1/orders/{id}/pay", h.auth.RequirePermission(rbac.OrderOwn)(h.pay))
	mux.HandleFunc("POST /api/v1/payments/ipn", h.ipn) // no login: the signature is the check
}
