package auth

import (
	"context"
	"errors"
	"log/slog"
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

// RequirePermission lets a request through only if the sender's role may do
// perm (rbac.Matrix). It checks the login first, so the two answers differ:
//
//	401: we don't know who you are (no token, bad token)
//	403: we know you, and your role may not do this
//
// A route uses it like RequireLogin:
//
//	mux.HandleFunc("POST /api/v1/categories", svc.RequirePermission(rbac.CategoryWrite)(h.create))
func (s *Service) RequirePermission(perm string) func(http.HandlerFunc) http.HandlerFunc {
	return func(next http.HandlerFunc) http.HandlerFunc {
		return s.RequireLogin(func(w http.ResponseWriter, r *http.Request) {
			c, _ := ClaimsFrom(r.Context())
			if !s.perms.Can(c.Role, perm) {
				slog.Info("permission denied", "user_id", c.UserID, "role", c.Role, "perm", perm)
				httpx.Error(w, http.StatusForbidden, "you don't have permission: "+perm)
				return
			}
			next(w, r)
		})
	}
}

// Can says whether the request carries a valid token whose role may do
// perm. It never answers by itself: it is for public routes that show
// more to some roles, like switched-off products to managers (Lesson 15).
func (s *Service) Can(r *http.Request, perm string) bool {
	raw, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
	if !ok {
		return false
	}
	c, err := s.parseAccess(raw)
	return err == nil && s.perms.Can(c.Role, perm)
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
