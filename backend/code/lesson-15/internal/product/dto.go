package product

import (
	"strings"
	"time"

	"shopapi/internal/httpx"
)

type productRequest struct {
	Category    string `json:"category" validate:"required,slug"` // a category slug, like "toys"
	Name        string `json:"name" validate:"required,max=120"`
	Slug        string `json:"slug" validate:"required,max=120,slug"` // empty: made from the name
	Description string `json:"description" validate:"max=2000"`
	PricePaisa  int64  `json:"price_paisa" validate:"required,gt=0"`
	IsActive    *bool  `json:"is_active"` // missing: true, on sale at once
}

func (r *productRequest) Normalize() {
	r.Name = strings.TrimSpace(r.Name)
	r.Slug = strings.TrimSpace(r.Slug)
	r.Description = strings.TrimSpace(r.Description)
	if r.Slug == "" {
		r.Slug = Slugify(r.Name)
	}
}

func (r productRequest) fields() Fields {
	active := r.IsActive == nil || *r.IsActive
	return Fields{Category: r.Category, Name: r.Name, Slug: r.Slug, Description: r.Description,
		PricePaisa: r.PricePaisa, IsActive: active}
}

// stockRequest is {"stock": 25}. A pointer, so a missing stock is "is
// required" while 0 (sold out) is allowed.
type stockRequest struct {
	Stock *int `json:"stock" validate:"required,gte=0,lte=100000"`
}

type productResponse struct {
	ID          int64     `json:"id"`
	CategoryID  int64     `json:"category_id"`
	Name        string    `json:"name"`
	Slug        string    `json:"slug"`
	Description string    `json:"description"`
	PricePaisa  int64     `json:"price_paisa"`
	Stock       int       `json:"stock"`
	IsActive    bool      `json:"is_active"`
	CreatedAt   time.Time `json:"created_at"`
}

func toResponse(p Product) productResponse {
	return productResponse{ID: p.ID, CategoryID: p.CategoryID, Name: p.Name, Slug: p.Slug,
		Description: p.Description, PricePaisa: p.PricePaisa, Stock: p.Stock, IsActive: p.IsActive,
		CreatedAt: p.CreatedAt}
}

// listResponse: meta only with page numbers; next_cursor is null on the
// last page.
type listResponse struct {
	Data       []productResponse `json:"data"`
	Meta       *httpx.Meta       `json:"meta,omitempty"`
	NextCursor *string           `json:"next_cursor"`
}
