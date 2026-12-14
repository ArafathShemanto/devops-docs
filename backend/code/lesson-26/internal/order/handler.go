package order

import (
	"errors"
	"log/slog"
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
//
//	@Summary	Checkout: turn the cart into an order
//	@Tags		orders
//	@Accept		json
//	@Produce	json
//	@Security	BearerAuth
//	@Param		Idempotency-Key	header		string				true	"a new random value per checkout"
//	@Param		body			body		checkoutRequest		true	"coupon_code is optional"
//	@Success	201				{object}	orderResponse		"order placed"
//	@Success	200				{object}	orderResponse		"same key and body again: the first order"
//	@Failure	400				{object}	httpx.ErrorResponse	"no Idempotency-Key"
//	@Failure	401				{object}	httpx.ErrorResponse	"login required, or the token expired"
//	@Failure	403				{object}	httpx.ErrorResponse	"needs cart:use (customers)"
//	@Failure	409				{object}	httpx.ErrorResponse	"cart is empty, or not enough stock"
//	@Failure	422				{object}	httpx.ErrorResponse
//	@Router		/orders [post]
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
//
//	@Summary	Orders: staff and up see all, customers their own
//	@Tags		orders
//	@Produce	json
//	@Security	BearerAuth
//	@Param		status		query		string	false	"pending_payment, paid, processing, shipped, delivered, cancelled or refunded"
//	@Param		user_id		query		int		false	"only with order:read_all"
//	@Param		page		query		int		false	"1, 2, ..."
//	@Param		per_page	query		int		false	"at most 100"
//	@Success	200			{object}	listResponse
//	@Failure	400			{object}	httpx.ErrorResponse
//	@Failure	401			{object}	httpx.ErrorResponse	"login required, or the token expired"
//	@Router		/orders [get]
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
//
//	@Summary	One order
//	@Tags		orders
//	@Produce	json
//	@Security	BearerAuth
//	@Param		id	path		int	true	"order id"
//	@Success	200	{object}	orderResponse
//	@Failure	401	{object}	httpx.ErrorResponse	"login required, or the token expired"
//	@Failure	404	{object}	httpx.ErrorResponse	"no such order, or not yours"
//	@Router		/orders/{id} [get]
func (h *Handler) get(w http.ResponseWriter, r *http.Request) {
	id, ok := httpx.PathID(w, r)
	if !ok {
		return
	}
	o, err := h.svc.Get(r.Context(), h.viewer(r), id)
	h.answer(w, r, o, err)
}

// setStatus: PATCH /api/v1/orders/{id}/status {"status": "shipped"}
// Two checks, in this order: is the move allowed at all (409), and may
// your role make it (403).
//
//	@Summary		Move an order to its next status
//	@Description	processing, shipped, delivered: order:status. refunded: order:refund. paid: only the payment itself.
//	@Tags			orders
//	@Accept			json
//	@Produce		json
//	@Security		BearerAuth
//	@Param			id		path		int				true	"order id"
//	@Param			body	body		statusRequest	true	"the new status"
//	@Success		200		{object}	orderResponse
//	@Failure		401		{object}	httpx.ErrorResponse	"login required, or the token expired"
//	@Failure		403		{object}	httpx.ErrorResponse	"your role may not make this move"
//	@Failure		404		{object}	httpx.ErrorResponse
//	@Failure		409		{object}	httpx.ErrorResponse	"the move is not allowed, or the order changed meanwhile"
//	@Failure		422		{object}	httpx.ErrorResponse
//	@Router			/orders/{id}/status [patch]
func (h *Handler) setStatus(w http.ResponseWriter, r *http.Request) {
	id, ok := httpx.PathID(w, r)
	if !ok {
		return
	}
	var req statusRequest
	if !httpx.DecodeValid(w, r, &req) {
		return
	}
	v := h.viewer(r)
	o, err := h.svc.Get(r.Context(), v, id)
	if err != nil {
		h.answer(w, r, o, err)
		return
	}
	perm, ok := Rule(o.Status, req.Status)
	if !ok {
		h.answer(w, r, o, MoveError{From: o.Status, To: req.Status})
		return
	}
	if !h.auth.Can(r, perm) {
		slog.Info("permission denied", "user_id", v.UserID, "perm", perm, "order_id", id)
		httpx.Error(w, http.StatusForbidden, "you don't have permission: "+perm)
		return
	}
	o, err = h.svc.ChangeStatus(r.Context(), v.UserID, id, o.Status, req.Status)
	h.answer(w, r, o, err)
}

// cancel: POST /api/v1/orders/{id}/cancel
// A customer takes back their own order while it is not paid yet.
//
//	@Summary	Cancel my unpaid order (stock goes back)
//	@Tags		orders
//	@Produce	json
//	@Security	BearerAuth
//	@Param		id	path		int	true	"order id"
//	@Success	200	{object}	orderResponse
//	@Failure	401	{object}	httpx.ErrorResponse	"login required, or the token expired"
//	@Failure	404	{object}	httpx.ErrorResponse	"no such order, or not yours"
//	@Failure	409	{object}	httpx.ErrorResponse	"only an unpaid order can be cancelled"
//	@Router		/orders/{id}/cancel [post]
func (h *Handler) cancel(w http.ResponseWriter, r *http.Request) {
	id, ok := httpx.PathID(w, r)
	if !ok {
		return
	}
	c, _ := auth.ClaimsFrom(r.Context())
	o, err := h.svc.Get(r.Context(), Viewer{UserID: c.UserID}, id) // own orders only, whatever the role
	if err != nil {
		h.answer(w, r, o, err)
		return
	}
	if _, ok := Rule(o.Status, Cancelled); !ok {
		h.answer(w, r, o, MoveError{From: o.Status, To: Cancelled})
		return
	}
	o, err = h.svc.ChangeStatus(r.Context(), c.UserID, id, o.Status, Cancelled)
	h.answer(w, r, o, err)
}

// answer sends the order, or turns a status change's error into a status.
func (h *Handler) answer(w http.ResponseWriter, r *http.Request, o Order, err error) {
	var bad MoveError
	switch {
	case errors.Is(err, ErrNotFound):
		httpx.Error(w, http.StatusNotFound, err.Error())
	case errors.As(err, &bad), errors.Is(err, ErrChanged):
		httpx.Error(w, http.StatusConflict, err.Error())
	case err != nil:
		httpx.ServerError(w, r, err)
	default:
		httpx.JSON(w, http.StatusOK, toResponse(o))
	}
}
