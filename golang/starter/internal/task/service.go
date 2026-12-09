package task

import (
	"context"
	"errors"
)

var ErrNotFound = errors.New("task not found")

// Service holds the task rules. Put checks that need more than one field or
// the database here; input shape is checked earlier by the tags in dto.go.
type Service struct {
	repo Repository
}

func NewService(repo Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) List(ctx context.Context, q ListQuery) ([]Task, int64, error) {
	return s.repo.List(ctx, q)
}

func (s *Service) Get(ctx context.Context, id int64) (Task, error) {
	return s.repo.Get(ctx, id)
}

func (s *Service) Create(ctx context.Context, req CreateRequest) (Task, error) {
	return s.repo.Create(ctx, Task{Title: req.Title})
}

func (s *Service) Update(ctx context.Context, id int64, req UpdateRequest) (Task, error) {
	return s.repo.Update(ctx, Task{ID: id, Title: req.Title, Done: *req.Done})
}

func (s *Service) Delete(ctx context.Context, id int64) error {
	return s.repo.Delete(ctx, id)
}
