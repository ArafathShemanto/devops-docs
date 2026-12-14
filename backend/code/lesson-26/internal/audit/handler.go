package audit

import (
	"net/http"
	"strconv"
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

type recordResponse struct {
	ID         int64          `json:"id"`
	ActorID    *int64         `json:"actor_id"`
	Action     string         `json:"action"`
	TargetType string         `json:"target_type"`
	TargetID   int64          `json:"target_id"`
	Details    map[string]any `json:"details"`
	CreatedAt  time.Time      `json:"created_at"`
}

// list: GET /api/v1/audit-logs?target_type=user&target_id=6
//
//	@Summary	Who changed what (newest first)
//	@Tags		audit
//	@Produce	json
//	@Security	BearerAuth
//	@Param		target_type	query		string	false	"user, product or order"
//	@Param		target_id	query		int		false	"the changed row's id"
//	@Success	200			{object}	object{data=[]recordResponse}
//	@Failure	400			{object}	httpx.ErrorResponse
//	@Failure	401			{object}	httpx.ErrorResponse	"login required, or the token expired"
//	@Failure	403			{object}	httpx.ErrorResponse	"needs audit:read"
//	@Router		/audit-logs [get]
func (h *Handler) list(w http.ResponseWriter, r *http.Request) {
	var targetID int64
	if v := r.URL.Query().Get("target_id"); v != "" {
		id, err := strconv.ParseInt(v, 10, 64)
		if err != nil {
			httpx.Error(w, http.StatusBadRequest, "target_id must be a number")
			return
		}
		targetID = id
	}
	rs, err := h.svc.List(r.Context(), r.URL.Query().Get("target_type"), targetID)
	if err != nil {
		httpx.ServerError(w, r, err)
		return
	}
	out := struct {
		Data []recordResponse `json:"data"`
	}{Data: make([]recordResponse, 0, len(rs))}
	for _, x := range rs {
		out.Data = append(out.Data, recordResponse{
			ID: x.ID, ActorID: x.ActorID, Action: x.Action, TargetType: x.TargetType,
			TargetID: x.TargetID, Details: x.Details, CreatedAt: x.CreatedAt,
		})
	}
	httpx.JSON(w, http.StatusOK, out)
}
