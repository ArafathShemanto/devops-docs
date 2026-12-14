package user

import (
	"net/http"

	"shopapi/internal/rbac"
)

func (h *Handler) Register(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/v1/users", h.auth.RequirePermission(rbac.UserRead)(h.list))
	mux.HandleFunc("PATCH /api/v1/users/{id}/role", h.auth.RequirePermission(rbac.UserRole)(h.changeRole))
}
