package address

import (
	"errors"
	"net/http"

	"shopapi/internal/auth"
	"shopapi/internal/httpx"
)

type Handler struct {
	svc  *Service
	auth *auth.Service // for RequireLogin
}

func NewHandler(svc *Service, authService *auth.Service) *Handler {
	return &Handler{svc: svc, auth: authService}
}

// me is the logged-in user's id. Every route here is behind RequireLogin,
// so the claims are always there.
func me(r *http.Request) int64 {
	c, _ := auth.ClaimsFrom(r.Context())
	return c.UserID
}

// list: GET /api/v1/addresses (only your own)
func (h *Handler) list(w http.ResponseWriter, r *http.Request) {
	as, err := h.svc.List(r.Context(), me(r))
	if err != nil {
		httpx.ServerError(w, r, err)
		return
	}
	out := listResponse{Data: make([]addressResponse, 0, len(as))}
	for _, a := range as {
		out.Data = append(out.Data, toResponse(a))
	}
	httpx.JSON(w, http.StatusOK, out)
}

// get: GET /api/v1/addresses/{id}
func (h *Handler) get(w http.ResponseWriter, r *http.Request) {
	id, ok := httpx.PathID(w, r)
	if !ok {
		return
	}
	a, err := h.svc.Get(r.Context(), me(r), id)
	answer(w, r, http.StatusOK, a, err)
}

// create: POST /api/v1/addresses
func (h *Handler) create(w http.ResponseWriter, r *http.Request) {
	var req addressRequest
	if !httpx.DecodeValid(w, r, &req) {
		return
	}
	a, err := h.svc.Create(r.Context(), me(r), req.fields())
	answer(w, r, http.StatusCreated, a, err)
}

// update: PUT /api/v1/addresses/{id}
func (h *Handler) update(w http.ResponseWriter, r *http.Request) {
	id, ok := httpx.PathID(w, r)
	if !ok {
		return
	}
	var req addressRequest
	if !httpx.DecodeValid(w, r, &req) {
		return
	}
	a, err := h.svc.Update(r.Context(), me(r), id, req.fields())
	answer(w, r, http.StatusOK, a, err)
}

// delete: DELETE /api/v1/addresses/{id}
func (h *Handler) delete(w http.ResponseWriter, r *http.Request) {
	id, ok := httpx.PathID(w, r)
	if !ok {
		return
	}
	if err := h.svc.Delete(r.Context(), me(r), id); err != nil {
		answer(w, r, 0, Address{}, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// answer: someone else's address and no address at all get the same 404,
// so a stranger can't even learn that the id exists.
func answer(w http.ResponseWriter, r *http.Request, status int, a Address, err error) {
	switch {
	case errors.Is(err, ErrNotFound):
		httpx.Error(w, http.StatusNotFound, err.Error())
	case err != nil:
		httpx.ServerError(w, r, err)
	default:
		httpx.JSON(w, status, toResponse(a))
	}
}
