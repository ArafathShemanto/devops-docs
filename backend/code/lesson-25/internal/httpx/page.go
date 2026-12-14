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
	page, ok := QueryPositive(w, r, "page", 1)
	if !ok {
		return PageQuery{}, false
	}
	perPage, ok := QueryPositive(w, r, "per_page", defaultPerPage)
	if !ok {
		return PageQuery{}, false
	}
	return PageQuery{Page: int(min(page, 1_000_000)), PerPage: int(min(perPage, maxPerPage))}, true
}

// QueryPositive reads ?name= as a whole number of 1 or more; a missing one
// gives def. Anything else is a malformed query: it answers 400 itself and
// returns false.
func QueryPositive(w http.ResponseWriter, r *http.Request, name string, def int64) (int64, bool) {
	v := r.URL.Query().Get(name)
	if v == "" {
		return def, true
	}
	n, err := strconv.ParseInt(v, 10, 64)
	if err != nil || n < 1 {
		Error(w, http.StatusBadRequest, name+" must be a positive whole number")
		return 0, false
	}
	return n, true
}

// Meta tells the client where a page sits in the whole list.
type Meta struct {
	Page     int   `json:"page"`
	PerPage  int   `json:"per_page"`
	Total    int64 `json:"total"`
	LastPage int   `json:"last_page"`
}

func NewMeta(q PageQuery, total int64) Meta {
	last := int((total + int64(q.PerPage) - 1) / int64(q.PerPage)) // round up
	return Meta{Page: q.Page, PerPage: q.PerPage, Total: total, LastPage: max(last, 1)}
}

// FieldError answers 422 for one field that breaks a rule the validate
// tags can't check, like "this category does not exist".
func FieldError(w http.ResponseWriter, field, msg string) {
	JSON(w, http.StatusUnprocessableEntity, ErrorResponse{
		Error:  field + " " + msg,
		Fields: map[string]string{field: msg},
	})
}
