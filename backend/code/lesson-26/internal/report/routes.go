package report

import (
	"net/http"

	"shopapi/internal/rbac"
)

func (h *Handler) Register(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/v1/reports/sales", h.auth.RequirePermission(rbac.ReportRead)(h.sales))
}
