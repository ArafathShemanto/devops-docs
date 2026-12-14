package auth

import (
	"context"
	"errors"
	"net/http"
	"strings"

	"github.com/golang-jwt/jwt/v5"

	"shopapi/internal/httpx"
)

type ctxKey int

const claimsKey ctxKey = 0

// RequireLogin lets a request through only with a valid access token:
//
//	Authorization: Bearer eyJhbGciOi...
//
// It has the httpx.Middleware shape, so a route uses it like this:
//
//	mux.HandleFunc("GET /api/v1/auth/me", svc.RequireLogin(h.me))
func (s *Service) RequireLogin(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		raw, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
		if !ok || raw == "" {
			unauthorized(w, "login required")
			return
		}
		c, err := s.parseAccess(raw)
		if errors.Is(err, jwt.ErrTokenExpired) {
			unauthorized(w, "token expired") // the client gets a new one and tries again
			return
		}
		if err != nil {
			unauthorized(w, "invalid token")
			return
		}
		next(w, r.WithContext(context.WithValue(r.Context(), claimsKey, c)))
	}
}

// ClaimsFrom returns who sent the request. ok is false outside RequireLogin.
func ClaimsFrom(ctx context.Context) (Claims, bool) {
	c, ok := ctx.Value(claimsKey).(Claims)
	return c, ok
}

// unauthorized answers 401. WWW-Authenticate is the standard way to say
// "send a Bearer token" (RFC 6750).
func unauthorized(w http.ResponseWriter, msg string) {
	w.Header().Set("WWW-Authenticate", "Bearer")
	httpx.Error(w, http.StatusUnauthorized, msg)
}
