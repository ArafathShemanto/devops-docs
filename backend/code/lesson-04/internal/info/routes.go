package info

import "net/http"

// Register adds this module's routes to the router.
func (h *Handler) Register(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/v1/info", h.get)
	mux.HandleFunc("POST /api/v1/echo", h.echo) // practice route for Lesson 4, gone in Lesson 5
}
