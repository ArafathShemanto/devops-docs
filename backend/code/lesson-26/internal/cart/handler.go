package cart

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

// me is the logged-in user. The cart in the URL is always "my cart": there
// is no user id to guess.
func me(r *http.Request) int64 {
	c, _ := auth.ClaimsFrom(r.Context())
	return c.UserID
}

// get: GET /api/v1/cart
//
//	@Summary	My cart, at today's prices
//	@Tags		cart
//	@Produce	json
//	@Security	BearerAuth
//	@Success	200	{object}	cartResponse
//	@Failure	401	{object}	httpx.ErrorResponse	"login required, or the token expired"
//	@Failure	403	{object}	httpx.ErrorResponse	"needs cart:use (customers)"
//	@Router		/cart [get]
func (h *Handler) get(w http.ResponseWriter, r *http.Request) {
	h.answer(w, r, nil)
}

// add: POST /api/v1/cart/items {"product_id": 7, "quantity": 2}
// The same product again adds to its quantity.
//
//	@Summary	Put a product in the cart (adds to its quantity)
//	@Tags		cart
//	@Accept		json
//	@Produce	json
//	@Security	BearerAuth
//	@Param		body	body		addRequest			true	"product_id and quantity"
//	@Success	200		{object}	cartResponse		"the whole cart"
//	@Failure	401		{object}	httpx.ErrorResponse	"login required, or the token expired"
//	@Failure	403		{object}	httpx.ErrorResponse	"needs cart:use (customers)"
//	@Failure	404		{object}	httpx.ErrorResponse	"product not found"
//	@Failure	409		{object}	httpx.ErrorResponse	"only N left, or out of stock"
//	@Failure	422		{object}	httpx.ErrorResponse
//	@Router		/cart/items [post]
func (h *Handler) add(w http.ResponseWriter, r *http.Request) {
	var req addRequest
	if !httpx.DecodeValid(w, r, &req) {
		return
	}
	h.answer(w, r, h.svc.Add(r.Context(), me(r), req.ProductID, req.Quantity))
}

// set: PUT /api/v1/cart/items/{id} {"quantity": 3}, id = the product's id
//
//	@Summary	Set a product's quantity in the cart
//	@Tags		cart
//	@Accept		json
//	@Produce	json
//	@Security	BearerAuth
//	@Param		id		path		int					true	"product id"
//	@Param		body	body		setRequest			true	"the new quantity"
//	@Success	200		{object}	cartResponse		"the whole cart"
//	@Failure	401		{object}	httpx.ErrorResponse	"login required, or the token expired"
//	@Failure	403		{object}	httpx.ErrorResponse	"needs cart:use (customers)"
//	@Failure	404		{object}	httpx.ErrorResponse	"product not found"
//	@Failure	409		{object}	httpx.ErrorResponse	"only N left, or out of stock"
//	@Failure	422		{object}	httpx.ErrorResponse
//	@Router		/cart/items/{id} [put]
func (h *Handler) set(w http.ResponseWriter, r *http.Request) {
	id, ok := httpx.PathID(w, r)
	if !ok {
		return
	}
	var req setRequest
	if !httpx.DecodeValid(w, r, &req) {
		return
	}
	h.answer(w, r, h.svc.Set(r.Context(), me(r), id, req.Quantity))
}

// remove: DELETE /api/v1/cart/items/{id}
//
//	@Summary	Take a product out of the cart
//	@Tags		cart
//	@Security	BearerAuth
//	@Param		id	path	int	true	"product id"
//	@Success	204
//	@Failure	401	{object}	httpx.ErrorResponse	"login required, or the token expired"
//	@Failure	403	{object}	httpx.ErrorResponse	"needs cart:use (customers)"
//	@Failure	404	{object}	httpx.ErrorResponse	"product not in cart"
//	@Router		/cart/items/{id} [delete]
func (h *Handler) remove(w http.ResponseWriter, r *http.Request) {
	id, ok := httpx.PathID(w, r)
	if !ok {
		return
	}
	if err := h.svc.Remove(r.Context(), me(r), id); err != nil {
		h.answer(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// clear: DELETE /api/v1/cart
//
//	@Summary	Empty the cart
//	@Tags		cart
//	@Security	BearerAuth
//	@Success	204
//	@Failure	401	{object}	httpx.ErrorResponse	"login required, or the token expired"
//	@Failure	403	{object}	httpx.ErrorResponse	"needs cart:use (customers)"
//	@Router		/cart [delete]
func (h *Handler) clear(w http.ResponseWriter, r *http.Request) {
	if err := h.svc.Clear(r.Context(), me(r)); err != nil {
		httpx.ServerError(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// answer turns the error of a change into a response, or (no error) sends
// the whole cart, so the client gets the new totals at once.
func (h *Handler) answer(w http.ResponseWriter, r *http.Request, err error) {
	var short StockError
	switch {
	case errors.Is(err, ErrNotFound), errors.Is(err, ErrNotInCart):
		httpx.Error(w, http.StatusNotFound, err.Error())
	case errors.As(err, &short):
		httpx.Error(w, http.StatusConflict, err.Error())
	case errors.Is(err, ErrTooMany):
		httpx.FieldError(w, "quantity", err.Error())
	case err != nil:
		httpx.ServerError(w, r, err)
	default:
		ls, err := h.svc.Lines(r.Context(), me(r))
		if err != nil {
			httpx.ServerError(w, r, err)
			return
		}
		httpx.JSON(w, http.StatusOK, toResponse(ls))
	}
}
