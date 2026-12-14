package category

import (
	"errors"
	"net/http"

	"shopapi/internal/auth"
	"shopapi/internal/httpx"
)

type Handler struct {
	svc  *Service
	auth *auth.Service // for RequirePermission
}

func NewHandler(svc *Service, authService *auth.Service) *Handler {
	return &Handler{svc: svc, auth: authService}
}

// list: GET /api/v1/categories (anyone, no login)
func (h *Handler) list(w http.ResponseWriter, r *http.Request) {
	cs, err := h.svc.List(r.Context())
	if err != nil {
		httpx.ServerError(w, r, err)
		return
	}
	out := listResponse{Data: make([]categoryResponse, 0, len(cs))}
	for _, c := range cs {
		out.Data = append(out.Data, toResponse(c))
	}
	httpx.JSON(w, http.StatusOK, out)
}

// create: POST /api/v1/categories {"name": "...", "slug": "..."}
func (h *Handler) create(w http.ResponseWriter, r *http.Request) {
	var req categoryRequest
	if !httpx.DecodeValid(w, r, &req) {
		return
	}
	c, err := h.svc.Create(r.Context(), req.Name, req.Slug)
	h.answer(w, r, http.StatusCreated, c, err)
}

// update: PUT /api/v1/categories/{id}
func (h *Handler) update(w http.ResponseWriter, r *http.Request) {
	id, ok := httpx.PathID(w, r)
	if !ok {
		return
	}
	var req categoryRequest
	if !httpx.DecodeValid(w, r, &req) {
		return
	}
	c, err := h.svc.Update(r.Context(), id, req.Name, req.Slug)
	h.answer(w, r, http.StatusOK, c, err)
}

// delete: DELETE /api/v1/categories/{id}
func (h *Handler) delete(w http.ResponseWriter, r *http.Request) {
	id, ok := httpx.PathID(w, r)
	if !ok {
		return
	}
	err := h.svc.Delete(r.Context(), id)
	if err != nil {
		h.answer(w, r, 0, Category{}, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// answer turns the service's result into a response.
func (h *Handler) answer(w http.ResponseWriter, r *http.Request, status int, c Category, err error) {
	switch {
	case errors.Is(err, ErrNotFound):
		httpx.Error(w, http.StatusNotFound, err.Error())
	case errors.Is(err, ErrSlugTaken), errors.Is(err, ErrInUse):
		httpx.Error(w, http.StatusConflict, err.Error())
	case err != nil:
		httpx.ServerError(w, r, err)
	default:
		httpx.JSON(w, status, toResponse(c))
	}
}
