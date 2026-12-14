package category

import (
	"strings"
	"time"
)

type categoryRequest struct {
	Name string `json:"name" validate:"required,max=50"`
	Slug string `json:"slug" validate:"required,max=60,slug"`
}

func (r *categoryRequest) Normalize() {
	r.Name = strings.TrimSpace(r.Name)
	r.Slug = strings.TrimSpace(r.Slug)
}

type categoryResponse struct {
	ID        int64     `json:"id"`
	Name      string    `json:"name"`
	Slug      string    `json:"slug"`
	CreatedAt time.Time `json:"created_at"`
}

func toResponse(c Category) categoryResponse {
	return categoryResponse{ID: c.ID, Name: c.Name, Slug: c.Slug, CreatedAt: c.CreatedAt}
}

// listResponse wraps a list in an object: {"data": [...]}. Later a list can
// get more fields (like next_cursor) without breaking old clients.
type listResponse struct {
	Data []categoryResponse `json:"data"`
}
