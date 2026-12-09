package task

import (
	"strings"

	"starter/internal/httpx"
)

// CreateRequest is the body of POST /api/tasks.
type CreateRequest struct {
	Title string `json:"title" validate:"required,max=200"`
}

// Normalize trims spaces before the tags are checked, so "  " is empty.
func (r *CreateRequest) Normalize() {
	r.Title = strings.TrimSpace(r.Title)
}

// UpdateRequest is the body of PUT /api/tasks/{id}: the whole task. Done is a
// pointer, so a missing field fails "required" instead of reading as false.
type UpdateRequest struct {
	Title string `json:"title" validate:"required,max=200"`
	Done  *bool  `json:"done" validate:"required"`
}

func (r *UpdateRequest) Normalize() {
	r.Title = strings.TrimSpace(r.Title)
}

// ListQuery is what GET /api/tasks accepts.
type ListQuery struct {
	Sort string // one of sortColumns
	Desc bool
	httpx.PageQuery
}

// sortColumns is the whitelist for ?sort=. Only these names ever reach SQL.
var sortColumns = []string{"id", "title", "created_at"}
