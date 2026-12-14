// Package product is the shop's catalog: what is for sale, at what price,
// and how many are left. Anyone may browse it; changing it needs a
// permission.
package product

import (
	"time"

	"gorm.io/gorm"
)

// Product is one row of the products table (00003_catalog.sql).
type Product struct {
	ID          int64
	CategoryID  int64
	Name        string
	Slug        string
	Description string
	PricePaisa  int64
	Stock       int
	IsActive    bool // false: switched off, not shown to customers
	CreatedAt   time.Time
	UpdatedAt   time.Time
	// Soft delete: Delete only sets deleted_at, and every GORM query skips
	// such rows. The row stays, because old orders still point to it.
	DeletedAt gorm.DeletedAt

	Images []Image // has many: product_images.product_id (Lesson 16)
}

// Fields is what product:write may set. Stock is not here: it changes
// only through PATCH /products/{id}/stock, so every change is audited.
type Fields struct {
	Category    string // category slug, like "toys"
	Name        string
	Slug        string
	Description string
	PricePaisa  int64
	IsActive    bool
}

// Filter is what the list was asked for. Every field may be empty.
type Filter struct {
	Search     string // ?q=: part of the name
	Category   string // ?category=: a category slug
	MinPrice   int64  // ?min_price= in paisa; 0 = no limit
	MaxPrice   int64  // ?max_price= in paisa; 0 = no limit
	InStock    bool   // ?in_stock=true: only stock > 0
	Sort       string // ?sort=: a key of sortColumns
	Order      string // ?order=: asc or desc
	ShowHidden bool   // also switched-off products (product:write only)
}

// sortColumns is the allowlist for ?sort=: the only names it may use, and
// the column each one means. ORDER BY can't take a $1 placeholder for a
// column, so the column name goes into the SQL text itself, and only text
// from this map may ever go there.
var sortColumns = map[string]string{
	"created_at": "created_at",
	"price":      "price_paisa",
	"name":       "name",
}
