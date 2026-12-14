package product

import (
	"errors"
	"net/http"
	"strconv"
	"strings"

	"shopapi/internal/auth"
	"shopapi/internal/httpx"
	"shopapi/internal/rbac"
)

type Handler struct {
	svc  *Service
	auth *auth.Service
}

func NewHandler(svc *Service, authService *auth.Service) *Handler {
	return &Handler{svc: svc, auth: authService}
}

// list: GET /api/v1/products (anyone)
//
//	?q=galaxy &category=toys &min_price= &max_price= (paisa) &in_stock=true
//	?sort=created_at|price|name &order=asc|desc
//	?page=2 &per_page=20, or ?cursor=<next_cursor of the page before>
func (h *Handler) list(w http.ResponseWriter, r *http.Request) {
	f, ok := parseFilter(w, r)
	if !ok {
		return
	}
	pq, ok := httpx.ParsePage(w, r)
	if !ok {
		return
	}
	// Managers also see switched-off products; everyone else sees what is
	// on sale.
	f.ShowHidden = h.auth.Can(r, rbac.ProductWrite)

	var after *cursor
	if raw := r.URL.Query().Get("cursor"); raw != "" {
		if r.URL.Query().Has("page") {
			httpx.Error(w, http.StatusBadRequest, "send page or cursor, not both")
			return
		}
		c, err := parseCursor(raw, f)
		if err != nil {
			httpx.Error(w, http.StatusBadRequest, err.Error())
			return
		}
		after = &c
	}

	ps, more, err := h.svc.List(r.Context(), f, after, pq)
	if err != nil {
		httpx.ServerError(w, r, err)
		return
	}
	out := listResponse{Data: make([]productResponse, 0, len(ps))}
	for _, p := range ps {
		out.Data = append(out.Data, toResponse(p))
	}
	if more {
		next := nextCursor(f, ps[len(ps)-1])
		out.NextCursor = &next
	}
	if after == nil { // page numbers need the total; a cursor walk never counts
		total, err := h.svc.Count(r.Context(), f)
		if err != nil {
			httpx.ServerError(w, r, err)
			return
		}
		meta := httpx.NewMeta(pq, total)
		out.Meta = &meta
	}
	httpx.JSON(w, http.StatusOK, out)
}

// parseFilter reads the list's query. A value that can't be read is a
// malformed request: 400.
func parseFilter(w http.ResponseWriter, r *http.Request) (Filter, bool) {
	q := r.URL.Query()
	f := Filter{
		Search:   strings.TrimSpace(q.Get("q")),
		Category: q.Get("category"),
		Sort:     q.Get("sort"),
		Order:    q.Get("order"),
	}
	if f.Sort == "" {
		f.Sort = "created_at"
	}
	if _, ok := sortColumns[f.Sort]; !ok {
		httpx.Error(w, http.StatusBadRequest, "sort must be one of: created_at, price, name")
		return Filter{}, false
	}
	switch f.Order {
	case "": // newest first; price and name low to high
		f.Order = "asc"
		if f.Sort == "created_at" {
			f.Order = "desc"
		}
	case "asc", "desc":
	default:
		httpx.Error(w, http.StatusBadRequest, "order must be asc or desc")
		return Filter{}, false
	}
	var ok bool
	if f.MinPrice, ok = httpx.QueryPositive(w, r, "min_price", 0); !ok {
		return Filter{}, false
	}
	if f.MaxPrice, ok = httpx.QueryPositive(w, r, "max_price", 0); !ok {
		return Filter{}, false
	}
	if v := q.Get("in_stock"); v != "" {
		b, err := strconv.ParseBool(v)
		if err != nil {
			httpx.Error(w, http.StatusBadRequest, "in_stock must be true or false")
			return Filter{}, false
		}
		f.InStock = b
	}
	return f, true
}

// get: GET /api/v1/products/{slug} (anyone)
func (h *Handler) get(w http.ResponseWriter, r *http.Request) {
	p, err := h.svc.Get(r.Context(), r.PathValue("slug"), h.auth.Can(r, rbac.ProductWrite))
	answer(w, r, http.StatusOK, p, err)
}

// create: POST /api/v1/products (product:write)
func (h *Handler) create(w http.ResponseWriter, r *http.Request) {
	var req productRequest
	if !httpx.DecodeValid(w, r, &req) {
		return
	}
	p, err := h.svc.Create(r.Context(), req.fields())
	answer(w, r, http.StatusCreated, p, err)
}

// update: PUT /api/v1/products/{id} (product:write)
func (h *Handler) update(w http.ResponseWriter, r *http.Request) {
	id, ok := httpx.PathID(w, r)
	if !ok {
		return
	}
	var req productRequest
	if !httpx.DecodeValid(w, r, &req) {
		return
	}
	p, err := h.svc.Update(r.Context(), id, req.fields())
	answer(w, r, http.StatusOK, p, err)
}

// setStock: PATCH /api/v1/products/{id}/stock {"stock": 25} (stock:write)
func (h *Handler) setStock(w http.ResponseWriter, r *http.Request) {
	id, ok := httpx.PathID(w, r)
	if !ok {
		return
	}
	var req stockRequest
	if !httpx.DecodeValid(w, r, &req) {
		return
	}
	c, _ := auth.ClaimsFrom(r.Context())
	p, err := h.svc.SetStock(r.Context(), c.UserID, id, *req.Stock)
	answer(w, r, http.StatusOK, p, err)
}

// delete: DELETE /api/v1/products/{id} (product:delete)
func (h *Handler) delete(w http.ResponseWriter, r *http.Request) {
	id, ok := httpx.PathID(w, r)
	if !ok {
		return
	}
	c, _ := auth.ClaimsFrom(r.Context())
	if err := h.svc.Delete(r.Context(), c.UserID, id); err != nil {
		answer(w, r, 0, Product{}, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func answer(w http.ResponseWriter, r *http.Request, status int, p Product, err error) {
	switch {
	case errors.Is(err, ErrNotFound):
		httpx.Error(w, http.StatusNotFound, err.Error())
	case errors.Is(err, ErrSlugTaken):
		httpx.Error(w, http.StatusConflict, err.Error())
	case errors.Is(err, ErrNoCategory):
		httpx.FieldError(w, "category", err.Error())
	case err != nil:
		httpx.ServerError(w, r, err)
	default:
		httpx.JSON(w, status, toResponse(p))
	}
}
