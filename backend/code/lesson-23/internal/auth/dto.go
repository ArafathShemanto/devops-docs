package auth

import (
	"strings"
	"time"
)

// registerRequest is everything a new customer may send. There is no role
// field: whatever else is in the body is refused (Lesson 4), so nobody can
// sign up as owner.
type registerRequest struct {
	Name     string `json:"name" validate:"required,max=100"`
	Email    string `json:"email" validate:"required,email,max=254"`
	Password string `json:"password" validate:"required,min=8,max=72"`
}

func (r *registerRequest) Normalize() {
	r.Name = strings.TrimSpace(r.Name)
	r.Email = strings.ToLower(strings.TrimSpace(r.Email))
}

// userResponse is what the API shows of a user. Never the password hash.
type userResponse struct {
	ID            int64     `json:"id"`
	Name          string    `json:"name"`
	Email         string    `json:"email"`
	Role          string    `json:"role"`
	EmailVerified bool      `json:"email_verified"`
	CreatedAt     time.Time `json:"created_at"`
}

func toUserResponse(u User) userResponse {
	return userResponse{
		ID:            u.ID,
		Name:          u.Name,
		Email:         u.Email,
		Role:          roleNames[u.RoleID],
		EmailVerified: u.EmailVerifiedAt != nil,
		CreatedAt:     u.CreatedAt,
	}
}

// meResponse is the user plus what their role may do, so an app can show
// only the buttons that will work. (The API still checks every request.)
type meResponse struct {
	userResponse
	Permissions []string `json:"permissions"`
}

type loginRequest struct {
	Email    string `json:"email" validate:"required,email,max=254"`
	Password string `json:"password" validate:"required,max=72"`
}

func (r *loginRequest) Normalize() {
	r.Email = strings.ToLower(strings.TrimSpace(r.Email))
}

type tokenResponse struct {
	AccessToken      string       `json:"access_token"`
	AccessExpiresAt  time.Time    `json:"access_expires_at"`
	RefreshToken     string       `json:"refresh_token,omitempty"` // empty for browsers: they get the cookie
	RefreshExpiresAt time.Time    `json:"refresh_expires_at"`
	User             userResponse `json:"user"`
}

func toTokenResponse(u User, t Tokens) tokenResponse {
	return tokenResponse{
		AccessToken:      t.Access,
		AccessExpiresAt:  t.AccessExpires,
		RefreshToken:     t.Refresh,
		RefreshExpiresAt: t.RefreshExpires,
		User:             toUserResponse(u),
	}
}

type refreshRequest struct {
	RefreshToken string `json:"refresh_token" validate:"required,max=100"`
}

type tokenRequest struct {
	Token string `json:"token" validate:"required,max=100"`
}

type forgotRequest struct {
	Email string `json:"email" validate:"required,email,max=254"`
}

func (r *forgotRequest) Normalize() {
	r.Email = strings.ToLower(strings.TrimSpace(r.Email))
}

type resetRequest struct {
	Token    string `json:"token" validate:"required,max=100"`
	Password string `json:"password" validate:"required,min=8,max=72"`
}

type messageResponse struct {
	Message string `json:"message"`
}
