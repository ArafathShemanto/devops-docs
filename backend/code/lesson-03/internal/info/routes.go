package info

import "net/http"

// Register adds this module's routes to the router.
func (h *Handler) Register(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/info", h.get)
}
