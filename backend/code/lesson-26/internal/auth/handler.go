package auth

import (
	"errors"
	"log/slog"
	"net/http"
	"slices"
	"time"

	"shopapi/internal/httpx"
	"shopapi/internal/platform/ratelimit"
)

type Handler struct {
	svc     *Service
	limiter ratelimit.Limiter // login tries (Lesson 22)
}

func NewHandler(svc *Service, limiter ratelimit.Limiter) *Handler {
	return &Handler{svc: svc, limiter: limiter}
}

// register: POST /api/v1/auth/register
//
//	@Summary	Sign up (always as a customer)
//	@Tags		auth
//	@Accept		json
//	@Produce	json
//	@Param		body	body		registerRequest	true	"name, email, password"
//	@Success	201		{object}	userResponse
//	@Failure	409		{object}	httpx.ErrorResponse	"email already registered"
//	@Failure	422		{object}	httpx.ErrorResponse
//	@Router		/auth/register [post]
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
//
//	@Summary	Log in
//	@Tags		auth
//	@Accept		json
//	@Produce	json
//	@Param		body	body		loginRequest	true	"email and password"
//	@Success	200		{object}	tokenResponse
//	@Failure	401		{object}	httpx.ErrorResponse	"wrong email or password"
//	@Failure	422		{object}	httpx.ErrorResponse
//	@Failure	429		{object}	httpx.ErrorResponse	"too many tries: wait Retry-After seconds"
//	@Router		/auth/login [post]
func (h *Handler) login(w http.ResponseWriter, r *http.Request) {
	var req loginRequest
	if !httpx.DecodeValid(w, r, &req) {
		return
	}
	// Password guessing (Lesson 22). One address may try 20 times a
	// minute: one machine trying many emails. One email may be tried 5
	// times in 15 minutes, from anywhere: many machines trying one account.
	byEmail := "rl:login:email:" + req.Email
	if !ratelimit.Check(w, r, h.limiter, "rl:login:ip:"+httpx.ClientIP(r), 20, time.Minute) ||
		!ratelimit.Check(w, r, h.limiter, byEmail, 5, 15*time.Minute) {
		return
	}
	u, t, err := h.svc.Login(r.Context(), req.Email, req.Password, r.UserAgent(), httpx.ClientIP(r))
	switch {
	case errors.Is(err, ErrBadLogin):
		httpx.Error(w, http.StatusUnauthorized, err.Error())
	case err != nil:
		httpx.ServerError(w, r, err)
	default:
		// The right password: the owner's earlier typos no longer count.
		if err := h.limiter.Reset(r.Context(), byEmail); err != nil {
			slog.Warn("rate limit: could not reset the login count", "err", err)
		}
		h.sendTokens(w, r, u, t)
	}
}

// refresh: POST /api/v1/auth/refresh
// The token comes in the body {"refresh_token": "..."} (apps) or in the
// refresh_token cookie (browsers).
//
//	@Summary		A new access token from a refresh token
//	@Description	Apps send the refresh token in the body, browsers in the refresh_token cookie. Each refresh token works once.
//	@Tags			auth
//	@Accept			json
//	@Produce		json
//	@Param			body	body		refreshRequest	false	"apps: the refresh token"
//	@Success		200		{object}	tokenResponse
//	@Failure		401		{object}	httpx.ErrorResponse	"missing, used or expired refresh token"
//	@Failure		403		{object}	httpx.ErrorResponse	"cookie sent from a website not in CORS_ORIGINS"
//	@Router			/auth/refresh [post]
func (h *Handler) refresh(w http.ResponseWriter, r *http.Request) {
	raw, ok := h.refreshToken(w, r)
	if !ok {
		return
	}
	u, t, err := h.svc.Refresh(r.Context(), raw, r.UserAgent(), httpx.ClientIP(r))
	switch {
	case errors.Is(err, ErrBadRefresh), errors.Is(err, ErrRefreshExpired),
		errors.Is(err, ErrSessionEnded), errors.Is(err, ErrRefreshReused):
		h.clearRefreshCookie(w)
		httpx.Error(w, http.StatusUnauthorized, err.Error())
	case err != nil:
		httpx.ServerError(w, r, err)
	default:
		h.sendTokens(w, r, u, t)
	}
}

// logout: POST /api/v1/auth/logout, the token in the body or the cookie.
//
//	@Summary	Log out this device
//	@Tags		auth
//	@Accept		json
//	@Param		body	body	refreshRequest	false	"apps: the refresh token"
//	@Success	204
//	@Failure	401	{object}	httpx.ErrorResponse	"refresh token required"
//	@Router		/auth/logout [post]
func (h *Handler) logout(w http.ResponseWriter, r *http.Request) {
	raw, ok := h.refreshToken(w, r)
	if !ok {
		return
	}
	if err := h.svc.Logout(r.Context(), raw); err != nil {
		httpx.ServerError(w, r, err)
		return
	}
	h.clearRefreshCookie(w)
	w.WriteHeader(http.StatusNoContent)
}

// logoutAll: POST /api/v1/auth/logout-all (login required)
//
//	@Summary	Log out every device
//	@Tags		auth
//	@Security	BearerAuth
//	@Success	204
//	@Failure	401	{object}	httpx.ErrorResponse	"login required, or the token expired"
//	@Router		/auth/logout-all [post]
func (h *Handler) logoutAll(w http.ResponseWriter, r *http.Request) {
	c, _ := ClaimsFrom(r.Context())
	if err := h.svc.LogoutAll(r.Context(), c.UserID); err != nil {
		httpx.ServerError(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// sendVerify: POST /api/v1/auth/verify-email/request (login required)
//
//	@Summary	Email me a verification link
//	@Tags		auth
//	@Produce	json
//	@Security	BearerAuth
//	@Success	202	{object}	messageResponse
//	@Failure	401	{object}	httpx.ErrorResponse	"login required, or the token expired"
//	@Failure	409	{object}	httpx.ErrorResponse	"email already verified"
//	@Router		/auth/verify-email/request [post]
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
//
//	@Summary	Verify the email with the token from the link
//	@Tags		auth
//	@Accept		json
//	@Produce	json
//	@Param		body	body	tokenRequest	true	"the token from the email"
//	@Success	204
//	@Failure	400	{object}	httpx.ErrorResponse	"invalid or expired token"
//	@Failure	422	{object}	httpx.ErrorResponse
//	@Router		/auth/verify-email [post]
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
//
//	@Summary	Email me a password reset link
//	@Tags		auth
//	@Accept		json
//	@Produce	json
//	@Param		body	body		forgotRequest	true	"the account's email"
//	@Success	202		{object}	messageResponse	"the same answer whether the email has an account or not"
//	@Failure	422		{object}	httpx.ErrorResponse
//	@Router		/auth/password/forgot [post]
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
//
//	@Summary	Set a new password with the token from the link
//	@Tags		auth
//	@Accept		json
//	@Produce	json
//	@Param		body	body	resetRequest	true	"token and the new password"
//	@Success	204
//	@Failure	400	{object}	httpx.ErrorResponse	"invalid or expired token"
//	@Failure	422	{object}	httpx.ErrorResponse
//	@Router		/auth/password/reset [post]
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
//
//	@Summary	Who am I?
//	@Tags		auth
//	@Produce	json
//	@Security	BearerAuth
//	@Success	200	{object}	meResponse
//	@Failure	401	{object}	httpx.ErrorResponse	"login required, or the token expired"
//	@Router		/auth/me [get]
func (h *Handler) me(w http.ResponseWriter, r *http.Request) {
	c, _ := ClaimsFrom(r.Context())
	u, err := h.svc.User(r.Context(), c.UserID)
	switch {
	case errors.Is(err, ErrNoUser): // deleted after the token was made
		unauthorized(w, "login required")
	case err != nil:
		httpx.ServerError(w, r, err)
	default:
		httpx.JSON(w, http.StatusOK, meResponse{
			userResponse: toUserResponse(u),
			Permissions:  h.svc.perms.Permissions(roleNames[u.RoleID]),
		})
	}
}

const refreshCookie = "refresh_token"

// sendTokens answers a login or a refresh. Browsers (they send an Origin
// header) get the refresh token only in a cookie that page JavaScript can't
// read; apps get it in the body.
func (h *Handler) sendTokens(w http.ResponseWriter, r *http.Request, u User, t Tokens) {
	if r.Header.Get("Origin") != "" {
		http.SetCookie(w, &http.Cookie{
			Name:     refreshCookie,
			Value:    t.Refresh,
			Path:     "/api/v1/auth", // sent only to the auth routes, not with every request
			Expires:  t.RefreshExpires,
			HttpOnly: true,                    // JavaScript can't read it: an XSS bug can't steal it
			Secure:   h.svc.cfg.CookieSecure,  // HTTPS only (COOKIE_SECURE=true in prod)
			SameSite: http.SameSiteStrictMode, // not sent with requests that start on another site
		})
		t.Refresh = ""
	}
	httpx.JSON(w, http.StatusOK, toTokenResponse(u, t))
}

// clearRefreshCookie tells the browser to delete the cookie (Max-Age=0).
func (h *Handler) clearRefreshCookie(w http.ResponseWriter) {
	http.SetCookie(w, &http.Cookie{
		Name: refreshCookie, Value: "", Path: "/api/v1/auth", MaxAge: -1,
		HttpOnly: true, Secure: h.svc.cfg.CookieSecure, SameSite: http.SameSiteStrictMode,
	})
}

// refreshToken finds the refresh token: in the JSON body if there is one,
// else in the cookie. A browser sends cookies on its own, so with a cookie
// the request must also come from one of our own websites (Origin). That
// stops another site's page from refreshing or logging out our users (CSRF).
func (h *Handler) refreshToken(w http.ResponseWriter, r *http.Request) (string, bool) {
	if r.ContentLength != 0 {
		var req refreshRequest
		if !httpx.DecodeValid(w, r, &req) {
			return "", false
		}
		return req.RefreshToken, true
	}
	c, err := r.Cookie(refreshCookie)
	if err != nil || c.Value == "" {
		httpx.Error(w, http.StatusUnauthorized, "refresh token required")
		return "", false
	}
	if !slices.Contains(h.svc.cfg.Origins, r.Header.Get("Origin")) {
		httpx.Error(w, http.StatusForbidden, "origin not allowed")
		return "", false
	}
	return c.Value, true
}
