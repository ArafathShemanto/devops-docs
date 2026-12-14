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
func (h *Handler) get(w http.ResponseWriter, r *http.Request) {
	h.answer(w, r, nil)
}

// add: POST /api/v1/cart/items {"product_id": 7, "quantity": 2}
// The same product again adds to its quantity.
func (h *Handler) add(w http.ResponseWriter, r *http.Request) {
	var req addRequest
	if !httpx.DecodeValid(w, r, &req) {
		return
	}
	h.answer(w, r, h.svc.Add(r.Context(), me(r), req.ProductID, req.Quantity))
}

// set: PUT /api/v1/cart/items/{id} {"quantity": 3}, id = the product's id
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
