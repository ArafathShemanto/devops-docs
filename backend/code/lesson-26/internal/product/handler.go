package product

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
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
//
//	@Summary	Products, with filters, sorting and paging
//	@Tags		products
//	@Produce	json
//	@Param		q			query		string	false	"part of the name"
//	@Param		category	query		string	false	"category slug"
//	@Param		min_price	query		int		false	"paisa"
//	@Param		max_price	query		int		false	"paisa"
//	@Param		in_stock	query		bool	false	"only products in stock"
//	@Param		sort		query		string	false	"created_at (default), price or name"
//	@Param		order		query		string	false	"asc or desc"
//	@Param		page		query		int		false	"1, 2, ..."
//	@Param		per_page	query		int		false	"at most 100"
//	@Param		cursor		query		string	false	"next_cursor of the page before (instead of page)"
//	@Success	200			{object}	listResponse
//	@Header		200			{string}	X-Cache	"HIT, MISS or BYPASS"
//	@Failure	400			{object}	httpx.ErrorResponse
//	@Router		/products [get]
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

	// The public list may come from the cache (Lesson 21). Managers also
	// see switched-off products, so their lists are never kept.
	key, from := "", "BYPASS"
	if !f.ShowHidden {
		asked := fmt.Sprintf("%+v|%+v|%s", f, pq, r.URL.Query().Get("cursor"))
		key, from = h.svc.listKey(r.Context(), asked), "MISS"
		if body, ok := h.svc.cachedList(r.Context(), key); ok {
			writeList(w, "HIT", body)
			return
		}
	}

	ps, more, err := h.svc.List(r.Context(), f, after, pq)
	if err != nil {
		httpx.ServerError(w, r, err)
		return
	}
	out := listResponse{Data: make([]productResponse, 0, len(ps))}
	for _, p := range ps {
		out.Data = append(out.Data, h.toResponse(p))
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
	body, err := json.Marshal(out)
	if err != nil {
		httpx.ServerError(w, r, err)
		return
	}
	body = append(body, '\n')
	h.svc.keepList(r.Context(), key, body)
	writeList(w, from, body)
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
//
//	@Summary	One product
//	@Tags		products
//	@Produce	json
//	@Param		slug	path		string	true	"product slug"
//	@Success	200		{object}	productResponse
//	@Failure	404		{object}	httpx.ErrorResponse	"product not found"
//	@Router		/products/{slug} [get]
func (h *Handler) get(w http.ResponseWriter, r *http.Request) {
	p, err := h.svc.Get(r.Context(), r.PathValue("slug"), h.auth.Can(r, rbac.ProductWrite))
	h.answer(w, r, http.StatusOK, p, err)
}

// create: POST /api/v1/products (product:write)
//
//	@Summary	Add a product (stock starts at 0)
//	@Tags		products
//	@Accept		json
//	@Produce	json
//	@Security	BearerAuth
//	@Param		body	body		productRequest	true	"the product"
//	@Success	201		{object}	productResponse
//	@Failure	401		{object}	httpx.ErrorResponse	"login required, or the token expired"
//	@Failure	403		{object}	httpx.ErrorResponse	"needs product:write"
//	@Failure	409		{object}	httpx.ErrorResponse	"slug already used"
//	@Failure	422		{object}	httpx.ErrorResponse
//	@Router		/products [post]
func (h *Handler) create(w http.ResponseWriter, r *http.Request) {
	var req productRequest
	if !httpx.DecodeValid(w, r, &req) {
		return
	}
	p, err := h.svc.Create(r.Context(), req.fields())
	h.answer(w, r, http.StatusCreated, p, err)
}

// update: PUT /api/v1/products/{id} (product:write)
//
//	@Summary	Change a product (not its stock)
//	@Tags		products
//	@Accept		json
//	@Produce	json
//	@Security	BearerAuth
//	@Param		id		path		int				true	"product id"
//	@Param		body	body		productRequest	true	"the product"
//	@Success	200		{object}	productResponse
//	@Failure	401		{object}	httpx.ErrorResponse	"login required, or the token expired"
//	@Failure	403		{object}	httpx.ErrorResponse	"needs product:write"
//	@Failure	404		{object}	httpx.ErrorResponse
//	@Failure	409		{object}	httpx.ErrorResponse	"slug already used"
//	@Failure	422		{object}	httpx.ErrorResponse
//	@Router		/products/{id} [put]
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
	h.answer(w, r, http.StatusOK, p, err)
}

// setStock: PATCH /api/v1/products/{id}/stock {"stock": 25} (stock:write)
//
//	@Summary	Set a product's stock
//	@Tags		products
//	@Accept		json
//	@Produce	json
//	@Security	BearerAuth
//	@Param		id		path		int				true	"product id"
//	@Param		body	body		stockRequest	true	"the new stock"
//	@Success	200		{object}	productResponse
//	@Failure	401		{object}	httpx.ErrorResponse	"login required, or the token expired"
//	@Failure	403		{object}	httpx.ErrorResponse	"needs stock:write"
//	@Failure	404		{object}	httpx.ErrorResponse
//	@Failure	422		{object}	httpx.ErrorResponse
//	@Router		/products/{id}/stock [patch]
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
	h.answer(w, r, http.StatusOK, p, err)
}

// delete: DELETE /api/v1/products/{id} (product:delete)
//
//	@Summary	Delete a product (soft delete)
//	@Tags		products
//	@Security	BearerAuth
//	@Param		id	path	int	true	"product id"
//	@Success	204
//	@Failure	401	{object}	httpx.ErrorResponse	"login required, or the token expired"
//	@Failure	403	{object}	httpx.ErrorResponse	"needs product:delete"
//	@Failure	404	{object}	httpx.ErrorResponse
//	@Router		/products/{id} [delete]
func (h *Handler) delete(w http.ResponseWriter, r *http.Request) {
	id, ok := httpx.PathID(w, r)
	if !ok {
		return
	}
	c, _ := auth.ClaimsFrom(r.Context())
	if err := h.svc.Delete(r.Context(), c.UserID, id); err != nil {
		h.answer(w, r, 0, Product{}, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) answer(w http.ResponseWriter, r *http.Request, status int, p Product, err error) {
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
		httpx.JSON(w, status, h.toResponse(p))
	}
}

// addImage: POST /api/v1/products/{id}/images (product:write)
// A multipart form with the picture in the field "image":
//
//	curl.exe -F "image=@requests/keyboard.png" ...
//
//	@Summary	Add a picture to a product
//	@Tags		products
//	@Accept		multipart/form-data
//	@Produce	json
//	@Security	BearerAuth
//	@Param		id		path		int		true	"product id"
//	@Param		image	formData	file	true	"JPEG, PNG or WebP, at most 2 MiB"
//	@Success	201		{object}	imageResponse
//	@Failure	400		{object}	httpx.ErrorResponse	"no form field named image"
//	@Failure	401		{object}	httpx.ErrorResponse	"login required, or the token expired"
//	@Failure	403		{object}	httpx.ErrorResponse	"needs product:write"
//	@Failure	404		{object}	httpx.ErrorResponse
//	@Failure	409		{object}	httpx.ErrorResponse	"a product can have at most 8 images"
//	@Failure	413		{object}	httpx.ErrorResponse	"image too big"
//	@Failure	415		{object}	httpx.ErrorResponse	"not a JPEG, PNG or WebP"
//	@Router		/products/{id}/images [post]
func (h *Handler) addImage(w http.ResponseWriter, r *http.Request) {
	id, ok := httpx.PathID(w, r)
	if !ok {
		return
	}
	// The picture plus a little room for the form's own lines.
	const maxBody = maxImageBytes + 64<<10
	// A body that says up front it is too big gets its answer before it
	// is sent at all.
	if r.ContentLength > maxBody {
		httpx.Error(w, http.StatusRequestEntityTooLarge, "image must be at most 2 MiB")
		return
	}
	// One that doesn't say (or lies) is cut off after maxBody bytes, before
	// it can fill memory or disk.
	r.Body = http.MaxBytesReader(w, r.Body, maxBody)
	file, _, err := r.FormFile("image")
	var tooBig *http.MaxBytesError
	switch {
	case errors.As(err, &tooBig):
		httpx.Error(w, http.StatusRequestEntityTooLarge, "image must be at most 2 MiB")
		return
	case err != nil:
		httpx.Error(w, http.StatusBadRequest, `send the picture as a multipart form field named "image"`)
		return
	}
	defer file.Close()
	data, err := io.ReadAll(io.LimitReader(file, maxImageBytes+1))
	if err != nil {
		httpx.ServerError(w, r, err)
		return
	}
	if len(data) > maxImageBytes {
		httpx.Error(w, http.StatusRequestEntityTooLarge, "image must be at most 2 MiB")
		return
	}

	// What the file is comes from its first bytes (a PNG starts with
	// \x89PNG), never from its name or the Content-Type the client sent:
	// both are only text the client chose.
	ct := http.DetectContentType(data)
	if _, ok := imageTypes[ct]; !ok {
		httpx.Error(w, http.StatusUnsupportedMediaType, "only JPEG, PNG and WebP images are allowed")
		return
	}

	img, err := h.svc.AddImage(r.Context(), id, ct, data)
	switch {
	case errors.Is(err, ErrNotFound):
		httpx.Error(w, http.StatusNotFound, err.Error())
	case errors.Is(err, ErrTooManyImages):
		httpx.Error(w, http.StatusConflict, err.Error())
	case err != nil:
		httpx.ServerError(w, r, err)
	default:
		httpx.JSON(w, http.StatusCreated, imageResponse{ID: img.ID, URL: h.svc.store.URL(img.ObjectKey),
			ContentType: img.ContentType, SizeBytes: img.SizeBytes})
	}
}

// deleteImage: DELETE /api/v1/products/{id}/images/{image_id} (product:write)
//
//	@Summary	Delete a product's picture
//	@Tags		products
//	@Security	BearerAuth
//	@Param		id			path	int	true	"product id"
//	@Param		image_id	path	int	true	"image id"
//	@Success	204
//	@Failure	401	{object}	httpx.ErrorResponse	"login required, or the token expired"
//	@Failure	403	{object}	httpx.ErrorResponse	"needs product:write"
//	@Failure	404	{object}	httpx.ErrorResponse	"image not found"
//	@Router		/products/{id}/images/{image_id} [delete]
func (h *Handler) deleteImage(w http.ResponseWriter, r *http.Request) {
	id, ok := httpx.PathID(w, r)
	if !ok {
		return
	}
	imageID, err := strconv.ParseInt(r.PathValue("image_id"), 10, 64)
	if err != nil || imageID < 1 {
		httpx.Error(w, http.StatusNotFound, ErrImageNotFound.Error())
		return
	}
	err = h.svc.DeleteImage(r.Context(), id, imageID)
	switch {
	case errors.Is(err, ErrImageNotFound):
		httpx.Error(w, http.StatusNotFound, err.Error())
	case err != nil:
		httpx.ServerError(w, r, err)
	default:
		w.WriteHeader(http.StatusNoContent)
	}
}
