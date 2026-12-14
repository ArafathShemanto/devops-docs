package address

import "net/http"

// Every route needs a login; whose addresses you see comes from that login.
func (h *Handler) Register(mux *http.ServeMux) {
	login := h.auth.RequireLogin

	mux.HandleFunc("GET /api/v1/addresses", login(h.list))
	mux.HandleFunc("POST /api/v1/addresses", login(h.create))
	mux.HandleFunc("GET /api/v1/addresses/{id}", login(h.get))
	mux.HandleFunc("PUT /api/v1/addresses/{id}", login(h.update))
	mux.HandleFunc("DELETE /api/v1/addresses/{id}", login(h.delete))
}
