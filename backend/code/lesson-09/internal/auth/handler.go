package auth

import (
	"errors"
	"net"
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

// login: POST /api/v1/auth/login
func (h *Handler) login(w http.ResponseWriter, r *http.Request) {
	var req loginRequest
	if !httpx.DecodeValid(w, r, &req) {
		return
	}
	u, t, err := h.svc.Login(r.Context(), req.Email, req.Password, r.UserAgent(), clientIP(r))
	switch {
	case errors.Is(err, ErrBadLogin):
		httpx.Error(w, http.StatusUnauthorized, err.Error())
	case err != nil:
		httpx.ServerError(w, r, err)
	default:
		httpx.JSON(w, http.StatusOK, toTokenResponse(u, t))
	}
}

// refresh: POST /api/v1/auth/refresh {"refresh_token": "..."}
func (h *Handler) refresh(w http.ResponseWriter, r *http.Request) {
	var req refreshRequest
	if !httpx.DecodeValid(w, r, &req) {
		return
	}
	u, t, err := h.svc.Refresh(r.Context(), req.RefreshToken, r.UserAgent(), clientIP(r))
	switch {
	case errors.Is(err, ErrBadRefresh), errors.Is(err, ErrRefreshExpired),
		errors.Is(err, ErrSessionEnded), errors.Is(err, ErrRefreshReused):
		httpx.Error(w, http.StatusUnauthorized, err.Error())
	case err != nil:
		httpx.ServerError(w, r, err)
	default:
		httpx.JSON(w, http.StatusOK, toTokenResponse(u, t))
	}
}

// logout: POST /api/v1/auth/logout {"refresh_token": "..."}
func (h *Handler) logout(w http.ResponseWriter, r *http.Request) {
	var req refreshRequest
	if !httpx.DecodeValid(w, r, &req) {
		return
	}
	if err := h.svc.Logout(r.Context(), req.RefreshToken); err != nil {
		httpx.ServerError(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// logoutAll: POST /api/v1/auth/logout-all (login required)
func (h *Handler) logoutAll(w http.ResponseWriter, r *http.Request) {
	c, _ := ClaimsFrom(r.Context())
	if err := h.svc.LogoutAll(r.Context(), c.UserID); err != nil {
		httpx.ServerError(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// sendVerify: POST /api/v1/auth/verify-email/request (login required)
func (h *Handler) sendVerify(w http.ResponseWriter, r *http.Request) {
	c, _ := ClaimsFrom(r.Context())
	err := h.svc.SendVerifyEmail(r.Context(), c.UserID)
	switch {
	case errors.Is(err, ErrAlreadyVerified):
		httpx.Error(w, http.StatusConflict, err.Error())
	case err != nil:
		httpx.ServerError(w, r, err)
	default:
		httpx.JSON(w, http.StatusAccepted, messageResponse{Message: "verification email sent"})
	}
}

// verifyEmail: POST /api/v1/auth/verify-email {"token": "..."}
func (h *Handler) verifyEmail(w http.ResponseWriter, r *http.Request) {
	var req tokenRequest
	if !httpx.DecodeValid(w, r, &req) {
		return
	}
	err := h.svc.VerifyEmail(r.Context(), req.Token)
	switch {
	case errors.Is(err, ErrBadToken):
		httpx.Error(w, http.StatusBadRequest, err.Error())
	case err != nil:
		httpx.ServerError(w, r, err)
	default:
		w.WriteHeader(http.StatusNoContent)
	}
}

// forgot: POST /api/v1/auth/password/forgot {"email": "..."}
// The same 202 whether the email has an account or not.
func (h *Handler) forgot(w http.ResponseWriter, r *http.Request) {
	var req forgotRequest
	if !httpx.DecodeValid(w, r, &req) {
		return
	}
	if err := h.svc.ForgotPassword(r.Context(), req.Email); err != nil {
		httpx.ServerError(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusAccepted, messageResponse{Message: "if that email has an account, a reset link is on its way"})
}

// reset: POST /api/v1/auth/password/reset {"token": "...", "password": "..."}
func (h *Handler) reset(w http.ResponseWriter, r *http.Request) {
	var req resetRequest
	if !httpx.DecodeValid(w, r, &req) {
		return
	}
	err := h.svc.ResetPassword(r.Context(), req.Token, req.Password)
	switch {
	case errors.Is(err, ErrBadToken):
		httpx.Error(w, http.StatusBadRequest, err.Error())
	case errors.Is(err, ErrPasswordTooLong):
		httpx.JSON(w, http.StatusUnprocessableEntity, httpx.ErrorResponse{
			Error:  "password must be at most 72 bytes",
			Fields: map[string]string{"password": "must be at most 72 bytes"},
		})
	case err != nil:
		httpx.ServerError(w, r, err)
	default:
		w.WriteHeader(http.StatusNoContent)
	}
}

// me: GET /api/v1/auth/me (login required). Who am I?
func (h *Handler) me(w http.ResponseWriter, r *http.Request) {
	c, _ := ClaimsFrom(r.Context())
	u, err := h.svc.User(r.Context(), c.UserID)
	switch {
	case errors.Is(err, ErrNoUser): // deleted after the token was made
		unauthorized(w, "login required")
	case err != nil:
		httpx.ServerError(w, r, err)
	default:
		httpx.JSON(w, http.StatusOK, toUserResponse(u))
	}
}

// clientIP is the address the request came from, without the port.
func clientIP(r *http.Request) string {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}
