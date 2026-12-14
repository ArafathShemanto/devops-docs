package coupon

import (
	"errors"
	"net/http"

	"shopapi/internal/auth"
	"shopapi/internal/httpx"
)

type Handler struct {
	svc  *Service
	auth *auth.Service
}

func NewHandler(svc *Service, authService *auth.Service) *Handler {
	return &Handler{svc: svc, auth: authService}
}

// list: GET /api/v1/coupons
func (h *Handler) list(w http.ResponseWriter, r *http.Request) {
	cs, err := h.svc.List(r.Context())
	if err != nil {
		httpx.ServerError(w, r, err)
		return
	}
	out := struct {
		Data []couponResponse `json:"data"`
	}{Data: make([]couponResponse, 0, len(cs))}
	for _, c := range cs {
		out.Data = append(out.Data, toResponse(c))
	}
	httpx.JSON(w, http.StatusOK, out)
}

// create: POST /api/v1/coupons {"code": "eid10", "percent_off": 10, "max_uses": 100}
func (h *Handler) create(w http.ResponseWriter, r *http.Request) {
	var req couponRequest
	if !httpx.DecodeValid(w, r, &req) {
		return
	}
	c, err := h.svc.Create(r.Context(), Fields{Code: req.Code, PercentOff: req.PercentOff,
		MaxUses: req.MaxUses, ExpiresAt: req.ExpiresAt})
	switch {
	case errors.Is(err, ErrCodeTaken):
		httpx.Error(w, http.StatusConflict, err.Error())
	case err != nil:
		httpx.ServerError(w, r, err)
	default:
		httpx.JSON(w, http.StatusCreated, toResponse(c))
	}
}
