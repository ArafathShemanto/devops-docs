package auth

import (
	"errors"
	"net/http"

	"shopapi/internal/httpx"
)

type Handler struct {
	svc *Service
}

func NewHandler(svc *Service) *Handler {
	return &Handler{svc: svc}
}

// register: POST /api/v1/auth/register
func (h *Handler) register(w http.ResponseWriter, r *http.Request) {
	var req registerRequest
	if !httpx.DecodeValid(w, r, &req) {
		return
	}
	u, err := h.svc.Register(r.Context(), req.Name, req.Email, req.Password)
	switch {
	case errors.Is(err, ErrEmailTaken):
		httpx.Error(w, http.StatusConflict, err.Error())
	case errors.Is(err, ErrPasswordTooLong):
		httpx.JSON(w, http.StatusUnprocessableEntity, httpx.ErrorResponse{
			Error:  "password must be at most 72 bytes",
			Fields: map[string]string{"password": "must be at most 72 bytes"},
		})
	case err != nil:
		httpx.ServerError(w, r, err)
	default:
		httpx.JSON(w, http.StatusCreated, toUserResponse(u))
	}
}
