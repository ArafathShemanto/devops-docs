package auth

import "net/http"

// Register adds the auth routes. (Register with a capital R is the Module
// method from Lesson 2; register is the sign-up handler.)
func (h *Handler) Register(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/v1/auth/register", h.register)
	mux.HandleFunc("POST /api/v1/auth/login", h.login)
	mux.HandleFunc("POST /api/v1/auth/refresh", h.refresh)
	mux.HandleFunc("POST /api/v1/auth/logout", h.logout)
	mux.HandleFunc("POST /api/v1/auth/logout-all", h.svc.RequireLogin(h.logoutAll))
	mux.HandleFunc("GET /api/v1/auth/me", h.svc.RequireLogin(h.me))

	mux.HandleFunc("POST /api/v1/auth/verify-email/request", h.svc.RequireLogin(h.sendVerify))
	mux.HandleFunc("POST /api/v1/auth/verify-email", h.verifyEmail)
	mux.HandleFunc("POST /api/v1/auth/password/forgot", h.forgot)
	mux.HandleFunc("POST /api/v1/auth/password/reset", h.reset)
}
