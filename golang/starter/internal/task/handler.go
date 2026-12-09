package task

import (
	"cmp"
	"errors"
	"net/http"
	"slices"
	"strings"

	"starter/internal/httpx"
)

// Handler turns HTTP requests into service calls. It holds no rules.
type Handler struct {
	svc   *Service
	admin httpx.Middleware // guards the routes that change tasks
}

func NewHandler(svc *Service, admin httpx.Middleware) *Handler {
	return &Handler{svc: svc, admin: admin}
}

// list godoc
//
//	@Summary	List tasks
//	@Tags		tasks
//	@Produce	json
//	@Param		sort		query		string	false	"Sort column"	Enums(id, title, created_at)
//	@Param		order		query		string	false	"Sort direction"	Enums(asc, desc)
//	@Param		page		query		int		false	"Page number, from 1"
//	@Param		per_page	query		int		false	"Rows per page, at most 100"
//	@Success	200			{object}	httpx.Page[task.Task]
//	@Failure	400			{object}	httpx.ErrorResponse
//	@Router		/api/tasks [get]
func (h *Handler) list(w http.ResponseWriter, r *http.Request) {
	page, ok := httpx.ParsePage(w, r)
	if !ok {
		return
	}
	q := r.URL.Query()
	lq := ListQuery{
		Sort:      cmp.Or(q.Get("sort"), "id"),
		Desc:      q.Get("order") == "desc",
		PageQuery: page,
	}
	if !slices.Contains(sortColumns, lq.Sort) {
		httpx.Error(w, http.StatusBadRequest, "sort must be one of "+strings.Join(sortColumns, ", "))
		return
	}
	if o := q.Get("order"); o != "" && o != "asc" && o != "desc" {
		httpx.Error(w, http.StatusBadRequest, "order must be asc or desc")
		return
	}
	tasks, total, err := h.svc.List(r.Context(), lq)
	if err != nil {
		httpx.ServerError(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusOK, httpx.NewPage(tasks, page, total))
}

// get godoc
//
//	@Summary	Get one task
//	@Tags		tasks
//	@Produce	json
//	@Param		id	path		int	true	"Task id"
//	@Success	200	{object}	task.Task
//	@Failure	404	{object}	httpx.ErrorResponse
//	@Router		/api/tasks/{id} [get]
func (h *Handler) get(w http.ResponseWriter, r *http.Request) {
	id, ok := httpx.PathID(w, r)
	if !ok {
		return
	}
	t, err := h.svc.Get(r.Context(), id)
	if err != nil {
		writeError(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusOK, t)
}

// create godoc
//
//	@Summary	Add a task
//	@Tags		tasks
//	@Accept		json
//	@Produce	json
//	@Security	BearerAuth
//	@Param		body	body		task.CreateRequest	true	"The new task"
//	@Success	201		{object}	task.Task
//	@Failure	401		{object}	httpx.ErrorResponse
//	@Failure	422		{object}	httpx.ErrorResponse
//	@Router		/api/tasks [post]
func (h *Handler) create(w http.ResponseWriter, r *http.Request) {
	var req CreateRequest
	if !httpx.DecodeValid(w, r, &req) {
		return
	}
	t, err := h.svc.Create(r.Context(), req)
	if err != nil {
		writeError(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusCreated, t)
}

// update godoc
//
//	@Summary	Replace a task
//	@Tags		tasks
//	@Accept		json
//	@Produce	json
//	@Security	BearerAuth
//	@Param		id		path		int					true	"Task id"
//	@Param		body	body		task.UpdateRequest	true	"Title and done"
//	@Success	200		{object}	task.Task
//	@Failure	401		{object}	httpx.ErrorResponse
//	@Failure	404		{object}	httpx.ErrorResponse
//	@Failure	422		{object}	httpx.ErrorResponse
//	@Router		/api/tasks/{id} [put]
func (h *Handler) update(w http.ResponseWriter, r *http.Request) {
	id, ok := httpx.PathID(w, r)
	if !ok {
		return
	}
	var req UpdateRequest
	if !httpx.DecodeValid(w, r, &req) {
		return
	}
	t, err := h.svc.Update(r.Context(), id, req)
	if err != nil {
		writeError(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusOK, t)
}

// delete godoc
//
//	@Summary	Delete a task
//	@Tags		tasks
//	@Security	BearerAuth
//	@Param		id	path	int	true	"Task id"
//	@Success	204
//	@Failure	401	{object}	httpx.ErrorResponse
//	@Failure	404	{object}	httpx.ErrorResponse
//	@Router		/api/tasks/{id} [delete]
func (h *Handler) delete(w http.ResponseWriter, r *http.Request) {
	id, ok := httpx.PathID(w, r)
	if !ok {
		return
	}
	if err := h.svc.Delete(r.Context(), id); err != nil {
		writeError(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// writeError maps service errors to status codes. Anything unknown is a 500
// that hides the cause from the client and logs it.
func writeError(w http.ResponseWriter, r *http.Request, err error) {
	if errors.Is(err, ErrNotFound) {
		httpx.Error(w, http.StatusNotFound, err.Error())
		return
	}
	httpx.ServerError(w, r, err)
}
