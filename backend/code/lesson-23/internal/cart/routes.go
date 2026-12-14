package cart

import (
	"net/http"

	"shopapi/internal/rbac"
)

func (h *Handler) Register(mux *http.ServeMux) {
	canUse := h.auth.RequirePermission(rbac.CartUse) // customers

	mux.HandleFunc("GET /api/v1/cart", canUse(h.get))
	mux.HandleFunc("POST /api/v1/cart/items", canUse(h.add))
	mux.HandleFunc("PUT /api/v1/cart/items/{id}", canUse(h.set))
	mux.HandleFunc("DELETE /api/v1/cart/items/{id}", canUse(h.remove))
	mux.HandleFunc("DELETE /api/v1/cart", canUse(h.clear))
}
