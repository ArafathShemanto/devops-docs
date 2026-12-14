package user

import (
	"errors"
	"net/http"
	"time"

	"shopapi/internal/auth"
	"shopapi/internal/httpx"
)

type Handler struct {
	svc  *Service
	auth *auth.Service
}

func NewHandler(svc *Service, authService *auth.Service) *Handler {
	return &Handler{svc: svc, auth: authService}
}

type roleRequest struct {
	Role string `json:"role" validate:"required,oneof=owner manager staff customer"`
}

type userResponse struct {
	ID        int64     `json:"id"`
	Name      string    `json:"name"`
	Email     string    `json:"email"`
	Role      string    `json:"role"`
	CreatedAt time.Time `json:"created_at"`
}

func toResponse(u User) userResponse {
	return userResponse{ID: u.ID, Name: u.Name, Email: u.Email, Role: auth.RoleName(u.RoleID), CreatedAt: u.CreatedAt}
}

// list: GET /api/v1/users?role=staff
//
//	@Summary	Users
//	@Tags		users
//	@Produce	json
//	@Security	BearerAuth
//	@Param		role	query		string	false	"owner, manager, staff or customer"
//	@Success	200		{object}	object{data=[]userResponse}
//	@Failure	400		{object}	httpx.ErrorResponse	"unknown role"
//	@Failure	401		{object}	httpx.ErrorResponse	"login required, or the token expired"
//	@Failure	403		{object}	httpx.ErrorResponse	"needs user:read"
//	@Router		/users [get]
func (h *Handler) list(w http.ResponseWriter, r *http.Request) {
	var roleID int16
	if name := r.URL.Query().Get("role"); name != "" {
		id, ok := auth.RoleID(name)
		if !ok {
			httpx.Error(w, http.StatusBadRequest, "unknown role: "+name)
			return
		}
		roleID = id
	}
	us, err := h.svc.List(r.Context(), roleID)
	if err != nil {
		httpx.ServerError(w, r, err)
		return
	}
	out := struct {
		Data []userResponse `json:"data"`
	}{Data: make([]userResponse, 0, len(us))}
	for _, u := range us {
		out.Data = append(out.Data, toResponse(u))
	}
	httpx.JSON(w, http.StatusOK, out)
}

// changeRole: PATCH /api/v1/users/{id}/role {"role": "manager"}
//
//	@Summary	Change a user's role
//	@Tags		users
//	@Accept		json
//	@Produce	json
//	@Security	BearerAuth
//	@Param		id		path		int			true	"user id"
//	@Param		body	body		roleRequest	true	"the new role"
//	@Success	200		{object}	userResponse
//	@Failure	401		{object}	httpx.ErrorResponse	"login required, or the token expired"
//	@Failure	403		{object}	httpx.ErrorResponse	"needs user:role"
//	@Failure	404		{object}	httpx.ErrorResponse
//	@Failure	409		{object}	httpx.ErrorResponse
//	@Failure	422		{object}	httpx.ErrorResponse
//	@Router		/users/{id}/role [patch]
func (h *Handler) changeRole(w http.ResponseWriter, r *http.Request) {
	id, ok := httpx.PathID(w, r)
	if !ok {
		return
	}
	var req roleRequest
	if !httpx.DecodeValid(w, r, &req) {
		return
	}
	role, _ := auth.RoleID(req.Role) // oneof above: always a real role
	c, _ := auth.ClaimsFrom(r.Context())

	u, err := h.svc.ChangeRole(r.Context(), c.UserID, id, role)
	switch {
	case errors.Is(err, ErrNotFound):
		httpx.Error(w, http.StatusNotFound, err.Error())
	case errors.Is(err, ErrSelf), errors.Is(err, ErrLastOwner):
		httpx.Error(w, http.StatusConflict, err.Error())
	case err != nil:
		httpx.ServerError(w, r, err)
	default:
		httpx.JSON(w, http.StatusOK, toResponse(u))
	}
}
