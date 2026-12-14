package order

import (
	"net/http"

	"shopapi/internal/rbac"
)

func (h *Handler) Register(mux *http.ServeMux) {
	login := h.auth.RequireLogin
	canBuy := h.auth.RequirePermission(rbac.CartUse) // customers: checkout empties their cart

	mux.HandleFunc("POST /api/v1/orders", canBuy(h.checkout))
	mux.HandleFunc("GET /api/v1/orders", login(h.list)) // whose orders: see viewer
	mux.HandleFunc("GET /api/v1/orders/{id}", login(h.get))
	// Who may make which move is in rules (status.go), not here.
	mux.HandleFunc("PATCH /api/v1/orders/{id}/status", login(h.setStatus))
	mux.HandleFunc("POST /api/v1/orders/{id}/cancel", login(h.cancel))
}
