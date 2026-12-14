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
//
//	@Summary	All coupons
//	@Tags		coupons
//	@Produce	json
//	@Security	BearerAuth
//	@Success	200	{object}	object{data=[]couponResponse}
//	@Failure	401	{object}	httpx.ErrorResponse	"login required, or the token expired"
//	@Failure	403	{object}	httpx.ErrorResponse	"needs coupon:write"
//	@Router		/coupons [get]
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
//
//	@Summary	Add a coupon
//	@Tags		coupons
//	@Accept		json
//	@Produce	json
//	@Security	BearerAuth
//	@Param		body	body		couponRequest	true	"the coupon"
//	@Success	201		{object}	couponResponse
//	@Failure	401		{object}	httpx.ErrorResponse	"login required, or the token expired"
//	@Failure	403		{object}	httpx.ErrorResponse	"needs coupon:write"
//	@Failure	409		{object}	httpx.ErrorResponse	"coupon code already exists"
//	@Failure	422		{object}	httpx.ErrorResponse
//	@Router		/coupons [post]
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
