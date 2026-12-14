package coupon

import (
	"net/http"

	"shopapi/internal/rbac"
)

func (h *Handler) Register(mux *http.ServeMux) {
	canWrite := h.auth.RequirePermission(rbac.CouponWrite) // owner, manager

	mux.HandleFunc("GET /api/v1/coupons", canWrite(h.list))
	mux.HandleFunc("POST /api/v1/coupons", canWrite(h.create))
}
