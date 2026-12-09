package auth

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

const secret = "test-secret-that-is-at-least-32-chars"

// fakeRepo knows one admin: admin@example.com / correct-horse.
type fakeRepo struct{ hash string }

func (f fakeRepo) ByEmail(_ context.Context, email string) (Admin, error) {
	if email != "admin@example.com" {
		return Admin{}, errAdminNotFound
	}
	return Admin{ID: 7, Email: email, PasswordHash: f.hash}, nil
}

func newService(t *testing.T, ttl time.Duration) *Service {
	t.Helper()
	hash, err := HashPassword("correct-horse")
	if err != nil {
		t.Fatal(err)
	}
	return NewService(fakeRepo{hash: hash}, secret, ttl)
}

func TestLogin(t *testing.T) {
	svc := newService(t, time.Hour)
	ctx := context.Background()

	res, err := svc.Login(ctx, LoginRequest{Email: "admin@example.com", Password: "correct-horse"})
	if err != nil {
		t.Fatalf("login: %v", err)
	}
	if id, err := svc.Verify(res.Token); err != nil || id != 7 {
		t.Fatalf("Verify = %d, %v; want 7, nil", id, err)
	}

	for _, req := range []LoginRequest{
		{Email: "admin@example.com", Password: "wrong"},
		{Email: "nobody@example.com", Password: "correct-horse"},
	} {
		if _, err := svc.Login(ctx, req); !errors.Is(err, ErrInvalidCredentials) {
			t.Fatalf("Login(%s) err = %v, want ErrInvalidCredentials", req.Email, err)
		}
	}
}

func TestRequireAdmin(t *testing.T) {
	svc := newService(t, time.Hour)
	good, err := svc.Login(context.Background(), LoginRequest{Email: "admin@example.com", Password: "correct-horse"})
	if err != nil {
		t.Fatal(err)
	}
	expired, err := newService(t, -time.Minute).Login(context.Background(), LoginRequest{Email: "admin@example.com", Password: "correct-horse"})
	if err != nil {
		t.Fatal(err)
	}
	otherSecret := NewService(fakeRepo{}, "another-secret-that-is-32-chars-long", time.Hour)
	forged, err := otherSecret.sign(7, time.Hour)
	if err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name   string
		header string
		want   int
	}{
		{"valid token", "Bearer " + good.Token, http.StatusOK},
		{"no header", "", http.StatusUnauthorized},
		{"not bearer", "Basic YWRtaW46YWRtaW4=", http.StatusUnauthorized},
		{"garbage", "Bearer abc.def.ghi", http.StatusUnauthorized},
		{"expired", "Bearer " + expired.Token, http.StatusUnauthorized},
		{"signed with another secret", "Bearer " + forged, http.StatusUnauthorized},
	}
	ok := func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusOK) }
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/api/tasks", nil)
			if tt.header != "" {
				req.Header.Set("Authorization", tt.header)
			}
			rec := httptest.NewRecorder()
			svc.RequireAdmin(ok)(rec, req)
			if rec.Code != tt.want {
				t.Fatalf("status = %d, want %d", rec.Code, tt.want)
			}
		})
	}
}
