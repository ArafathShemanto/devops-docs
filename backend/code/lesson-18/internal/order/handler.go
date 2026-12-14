package order

import (
	"errors"
	"net/http"

	"shopapi/internal/auth"
	"shopapi/internal/coupon"
	"shopapi/internal/httpx"
	"shopapi/internal/rbac"
)

type Handler struct {
	svc  *Service
	auth *auth.Service
}

func NewHandler(svc *Service, authService *auth.Service) *Handler {
	return &Handler{svc: svc, auth: authService}
}

// viewer: staff and up (order:read_all) see every order, customers their own.
func (h *Handler) viewer(r *http.Request) Viewer {
	c, _ := auth.ClaimsFrom(r.Context())
	return Viewer{UserID: c.UserID, All: h.auth.Can(r, rbac.OrderReadAll)}
}

// checkout: POST /api/v1/orders {"address_id": 1, "coupon_code": "EID10"}
// with the header Idempotency-Key: <a new random value per checkout>.
// A network error can make an app send the same checkout again; the same
// key then gets the first order back (200) instead of a second one.
func (h *Handler) checkout(w http.ResponseWriter, r *http.Request) {
	key := r.Header.Get("Idempotency-Key")
	if key == "" || len(key) > 100 {
		httpx.Error(w, http.StatusBadRequest, "send an Idempotency-Key header (1-100 characters), a new one per checkout")
		return
	}
	var req checkoutRequest
	if !httpx.DecodeValid(w, r, &req) {
		return
	}
	c, _ := auth.ClaimsFrom(r.Context())
	o, created, err := h.svc.Checkout(r.Context(), c.UserID, key, Input{AddressID: req.AddressID, CouponCode: req.CouponCode})
	var short StockError
	switch {
	case errors.Is(err, ErrNoAddress):
		httpx.FieldError(w, "address_id", err.Error())
	case errors.Is(err, coupon.ErrNotValid):
		httpx.FieldError(w, "coupon_code", err.Error())
	case errors.Is(err, ErrKeyReused):
		httpx.Error(w, http.StatusUnprocessableEntity, err.Error())
	case errors.Is(err, ErrEmptyCart), errors.As(err, &short):
		httpx.Error(w, http.StatusConflict, err.Error())
	case err != nil:
		httpx.ServerError(w, r, err)
	case created:
		httpx.JSON(w, http.StatusCreated, toResponse(o))
	default: // the same request again: the order it made the first time
		httpx.JSON(w, http.StatusOK, toResponse(o))
	}
}

// list: GET /api/v1/orders?status=paid&user_id=2&page=1&per_page=20
// (user_id only counts for order:read_all)
func (h *Handler) list(w http.ResponseWriter, r *http.Request) {
	f := Filter{Status: r.URL.Query().Get("status")}
	if f.Status != "" && !validStatus(f.Status) {
		httpx.Error(w, http.StatusBadRequest, "status must be one of: pending_payment, paid, processing, shipped, delivered, cancelled, refunded")
		return
	}
	userID, ok := httpx.QueryPositive(w, r, "user_id", 0)
	if !ok {
		return
	}
	f.UserID = userID
	pq, ok := httpx.ParsePage(w, r)
	if !ok {
		return
	}
	os, total, err := h.svc.List(r.Context(), h.viewer(r), f, pq)
	if err != nil {
		httpx.ServerError(w, r, err)
		return
	}
	out := listResponse{Data: make([]orderResponse, 0, len(os)), Meta: httpx.NewMeta(pq, total)}
	for _, o := range os {
		out.Data = append(out.Data, toResponse(o))
	}
	httpx.JSON(w, http.StatusOK, out)
}

// get: GET /api/v1/orders/{id}
func (h *Handler) get(w http.ResponseWriter, r *http.Request) {
	id, ok := httpx.PathID(w, r)
	if !ok {
		return
	}
	o, err := h.svc.Get(r.Context(), h.viewer(r), id)
	switch {
	case errors.Is(err, ErrNotFound):
		httpx.Error(w, http.StatusNotFound, err.Error())
	case err != nil:
		httpx.ServerError(w, r, err)
	default:
		httpx.JSON(w, http.StatusOK, toResponse(o))
	}
}
