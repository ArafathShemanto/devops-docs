// Package category is the shop's product groups: Mobile Phones, Books, ...
// Anyone may read them; only roles with category:write may change them.
package category

import "time"

// Category is one row of the categories table (00003_catalog.sql).
type Category struct {
	ID        int64
	Name      string
	Slug      string
	CreatedAt time.Time
}
