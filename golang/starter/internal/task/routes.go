package task

import "net/http"

// Register adds the task routes to mux. Anyone may read; only an admin may
// change. Wrap a read route in h.admin too if it should be private.
func (h *Handler) Register(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/tasks", h.list)
	mux.HandleFunc("GET /api/tasks/{id}", h.get)
	mux.HandleFunc("POST /api/tasks", h.admin(h.create))
	mux.HandleFunc("PUT /api/tasks/{id}", h.admin(h.update))
	mux.HandleFunc("DELETE /api/tasks/{id}", h.admin(h.delete))
}
