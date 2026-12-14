package category

import (
	"net/http"

	"shopapi/internal/rbac"
)

func (h *Handler) Register(mux *http.ServeMux) {
	canWrite := h.auth.RequirePermission(rbac.CategoryWrite)

	mux.HandleFunc("GET /api/v1/categories", h.list) // anyone, even without login
	mux.HandleFunc("POST /api/v1/categories", canWrite(h.create))
	mux.HandleFunc("PUT /api/v1/categories/{id}", canWrite(h.update))
	mux.HandleFunc("DELETE /api/v1/categories/{id}", canWrite(h.delete))
}
