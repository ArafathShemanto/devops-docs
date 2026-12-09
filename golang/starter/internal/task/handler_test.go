package task

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// fakeRepo stands in for the database, so these tests need no PostgreSQL.
type fakeRepo struct {
	err error
}

func (f fakeRepo) List(context.Context, ListQuery) ([]Task, int64, error) {
	return []Task{}, 0, f.err
}

func (f fakeRepo) Get(_ context.Context, id int64) (Task, error) {
	return Task{ID: id, Title: "Write tests"}, f.err
}

func (f fakeRepo) Create(_ context.Context, t Task) (Task, error) {
	t.ID = 1
	return t, f.err
}

func (f fakeRepo) Update(_ context.Context, t Task) (Task, error) { return t, f.err }

func (f fakeRepo) Delete(context.Context, int64) error { return f.err }

// allowAll stands in for the admin check; auth has its own tests.
func allowAll(next http.HandlerFunc) http.HandlerFunc { return next }

func TestHandlerStatus(t *testing.T) {
	notFound := fmt.Errorf("%w: id 9", ErrNotFound)
	tests := []struct {
		name         string
		method, path string
		body         string
		repoErr      error
		want         int
	}{
		{"list", http.MethodGet, "/api/tasks?sort=title&order=desc&page=2&per_page=5", "", nil, http.StatusOK},
		{"list bad sort", http.MethodGet, "/api/tasks?sort=password", "", nil, http.StatusBadRequest},
		{"get", http.MethodGet, "/api/tasks/1", "", nil, http.StatusOK},
		{"get unknown", http.MethodGet, "/api/tasks/9", "", notFound, http.StatusNotFound},
		{"get bad id", http.MethodGet, "/api/tasks/abc", "", nil, http.StatusBadRequest},
		{"create", http.MethodPost, "/api/tasks", `{"title":"Ship it"}`, nil, http.StatusCreated},
		{"create blank title", http.MethodPost, "/api/tasks", `{"title":"  "}`, nil, http.StatusUnprocessableEntity},
		{"create bad json", http.MethodPost, "/api/tasks", `{"title":`, nil, http.StatusBadRequest},
		{"update", http.MethodPut, "/api/tasks/1", `{"title":"Ship it","done":true}`, nil, http.StatusOK},
		{"update without done", http.MethodPut, "/api/tasks/1", `{"title":"Ship it"}`, nil, http.StatusUnprocessableEntity},
		{"update unknown", http.MethodPut, "/api/tasks/9", `{"title":"x","done":false}`, notFound, http.StatusNotFound},
		{"delete", http.MethodDelete, "/api/tasks/1", "", nil, http.StatusNoContent},
		{"database down", http.MethodGet, "/api/tasks", "", errors.New("connection refused"), http.StatusInternalServerError},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mux := http.NewServeMux()
			NewHandler(NewService(fakeRepo{err: tt.repoErr}), allowAll).Register(mux)
			rec := httptest.NewRecorder()
			mux.ServeHTTP(rec, httptest.NewRequest(tt.method, tt.path, strings.NewReader(tt.body)))
			if rec.Code != tt.want {
				t.Fatalf("status = %d, want %d (body %s)", rec.Code, tt.want, rec.Body)
			}
			if rec.Code == http.StatusInternalServerError && strings.Contains(rec.Body.String(), "refused") {
				t.Fatalf("500 leaked the cause: %s", rec.Body)
			}
		})
	}
}
