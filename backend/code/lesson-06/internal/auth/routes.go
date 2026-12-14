package auth

import "net/http"

// Register adds the auth routes. (Register with a capital R is the Module
// method from Lesson 2; register is the sign-up handler.)
func (h *Handler) Register(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/v1/auth/register", h.register)
}
