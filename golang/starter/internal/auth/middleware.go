package auth

import (
	"log/slog"
	"net/http"
	"strings"

	"starter/internal/httpx"
)

// RequireAdmin lets a request through only with a valid
// "Authorization: Bearer <token>" header. Anything else gets 401.
func (s *Service) RequireAdmin(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		token, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
		if !ok || token == "" {
			unauthorized(w)
			return
		}
		if _, err := s.Verify(token); err != nil {
			slog.Info("token rejected", "path", r.URL.Path, "err", err)
			unauthorized(w)
			return
		}
		next(w, r)
	}
}

func unauthorized(w http.ResponseWriter) {
	w.Header().Set("WWW-Authenticate", "Bearer")
	httpx.Error(w, http.StatusUnauthorized, ErrUnauthorized.Error())
}
