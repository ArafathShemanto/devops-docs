package auth

import (
	"errors"
	"net/http"

	"starter/internal/httpx"
)

// Handler turns HTTP requests into service calls.
type Handler struct {
	svc *Service
}

func NewHandler(svc *Service) *Handler {
	return &Handler{svc: svc}
}

// login godoc
//
//	@Summary	Log in as admin
//	@Tags		auth
//	@Accept		json
//	@Produce	json
//	@Param		body	body		auth.LoginRequest	true	"Email and password"
//	@Success	200		{object}	auth.LoginResponse
//	@Failure	401		{object}	httpx.ErrorResponse
//	@Failure	422		{object}	httpx.ErrorResponse
//	@Router		/api/auth/login [post]
func (h *Handler) login(w http.ResponseWriter, r *http.Request) {
	var req LoginRequest
	if !httpx.DecodeValid(w, r, &req) {
		return
	}
	res, err := h.svc.Login(r.Context(), req)
	if errors.Is(err, ErrInvalidCredentials) {
		httpx.Error(w, http.StatusUnauthorized, err.Error())
		return
	}
	if err != nil {
		httpx.ServerError(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusOK, res)
}
