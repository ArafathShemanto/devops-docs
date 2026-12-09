package httpx

import (
	"net/http"
	"strconv"
)

const (
	defaultPerPage = 20
	maxPerPage     = 100
)

// PageQuery is ?page= and ?per_page= from the URL.
type PageQuery struct {
	Page    int
	PerPage int
}

// Offset is how many rows come before this page.
func (q PageQuery) Offset() int {
	return (q.Page - 1) * q.PerPage
}

// ParsePage reads ?page= (default 1) and ?per_page= (default 20, at most
// 100). It answers 400 itself and returns false when a value is not a
// positive number.
func ParsePage(w http.ResponseWriter, r *http.Request) (PageQuery, bool) {
	page, ok := positive(w, r, "page", 1)
	if !ok {
		return PageQuery{}, false
	}
	perPage, ok := positive(w, r, "per_page", defaultPerPage)
	if !ok {
		return PageQuery{}, false
	}
	return PageQuery{Page: page, PerPage: min(perPage, maxPerPage)}, true
}

func positive(w http.ResponseWriter, r *http.Request, name string, def int) (int, bool) {
	v := r.URL.Query().Get(name)
	if v == "" {
		return def, true
	}
	n, err := strconv.Atoi(v)
	if err != nil || n < 1 {
		Error(w, http.StatusBadRequest, name+" must be a positive number")
		return 0, false
	}
	return n, true
}

// Meta tells the client where this page sits in the whole list.
type Meta struct {
	Page     int   `json:"page"`
	PerPage  int   `json:"per_page"`
	Total    int64 `json:"total"`
	LastPage int   `json:"last_page"`
}

// Page is the envelope every list endpoint returns:
//
//	{"data": [...], "meta": {"page": 1, "per_page": 20, "total": 8, "last_page": 1}}
type Page[T any] struct {
	Data []T  `json:"data"`
	Meta Meta `json:"meta"`
}

func NewPage[T any](data []T, q PageQuery, total int64) Page[T] {
	last := int((total + int64(q.PerPage) - 1) / int64(q.PerPage)) // round up
	return Page[T]{
		Data: data,
		Meta: Meta{Page: q.Page, PerPage: q.PerPage, Total: total, LastPage: max(last, 1)},
	}
}
