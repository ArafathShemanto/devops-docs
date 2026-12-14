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
//
//	@Summary	My addresses
//	@Tags		addresses
//	@Produce	json
//	@Security	BearerAuth
//	@Success	200	{object}	listResponse
//	@Failure	401	{object}	httpx.ErrorResponse	"login required, or the token expired"
//	@Router		/addresses [get]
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
//
//	@Summary	One of my addresses
//	@Tags		addresses
//	@Produce	json
//	@Security	BearerAuth
//	@Param		id	path		int	true	"address id"
//	@Success	200	{object}	addressResponse
//	@Failure	401	{object}	httpx.ErrorResponse	"login required, or the token expired"
//	@Failure	404	{object}	httpx.ErrorResponse	"no such address, or not yours"
//	@Router		/addresses/{id} [get]
func (h *Handler) get(w http.ResponseWriter, r *http.Request) {
	id, ok := httpx.PathID(w, r)
	if !ok {
		return
	}
	a, err := h.svc.Get(r.Context(), me(r), id)
	answer(w, r, http.StatusOK, a, err)
}

// create: POST /api/v1/addresses
//
//	@Summary	Add an address
//	@Tags		addresses
//	@Accept		json
//	@Produce	json
//	@Security	BearerAuth
//	@Param		body	body		addressRequest	true	"the address"
//	@Success	201		{object}	addressResponse
//	@Failure	401		{object}	httpx.ErrorResponse	"login required, or the token expired"
//	@Failure	422		{object}	httpx.ErrorResponse
//	@Router		/addresses [post]
func (h *Handler) create(w http.ResponseWriter, r *http.Request) {
	var req addressRequest
	if !httpx.DecodeValid(w, r, &req) {
		return
	}
	a, err := h.svc.Create(r.Context(), me(r), req.fields())
	answer(w, r, http.StatusCreated, a, err)
}

// update: PUT /api/v1/addresses/{id}
//
//	@Summary	Change one of my addresses
//	@Tags		addresses
//	@Accept		json
//	@Produce	json
//	@Security	BearerAuth
//	@Param		id		path		int				true	"address id"
//	@Param		body	body		addressRequest	true	"the address"
//	@Success	200		{object}	addressResponse
//	@Failure	401		{object}	httpx.ErrorResponse	"login required, or the token expired"
//	@Failure	404		{object}	httpx.ErrorResponse	"no such address, or not yours"
//	@Failure	422		{object}	httpx.ErrorResponse
//	@Router		/addresses/{id} [put]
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
//
//	@Summary	Delete one of my addresses
//	@Tags		addresses
//	@Security	BearerAuth
//	@Param		id	path	int	true	"address id"
//	@Success	204
//	@Failure	401	{object}	httpx.ErrorResponse	"login required, or the token expired"
//	@Failure	404	{object}	httpx.ErrorResponse	"no such address, or not yours"
//	@Router		/addresses/{id} [delete]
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
