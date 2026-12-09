package server

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
)

func get(h http.Handler, path string) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
	return rec
}

func TestProbes(t *testing.T) {
	up := func(context.Context) error { return nil }
	s := New(up, "pod-a", "1.2.3")

	if rec := get(s, "/healthz"); rec.Code != http.StatusOK {
		t.Fatalf("healthz = %d, want 200", rec.Code)
	}
	rec := get(s, "/readyz")
	if rec.Code != http.StatusOK {
		t.Fatalf("readyz = %d, want 200", rec.Code)
	}
	if got := rec.Header().Get("X-Served-By"); got != "pod-a" {
		t.Fatalf("X-Served-By = %q, want pod-a", got)
	}

	s.MarkNotReady()
	if rec := get(s, "/readyz"); rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("readyz while shutting down = %d, want 503", rec.Code)
	}
	if rec := get(s, "/healthz"); rec.Code != http.StatusOK {
		t.Fatalf("healthz while shutting down = %d, want 200", rec.Code)
	}

	down := New(func(context.Context) error { return errors.New("connection refused") }, "pod-a", "1.2.3")
	if rec := get(down, "/readyz"); rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("readyz with database down = %d, want 503", rec.Code)
	}
}
