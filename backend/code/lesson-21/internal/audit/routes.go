package audit

import (
	"net/http"

	"shopapi/internal/rbac"
)

func (h *Handler) Register(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/v1/audit-logs", h.auth.RequirePermission(rbac.AuditRead)(h.list))
}
