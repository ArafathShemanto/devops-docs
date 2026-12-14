package report

import (
	"fmt"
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

// sales: GET /api/v1/reports/sales?from=2026-12-01&to=2026-12-31
// Both days are Dhaka days, and both are included.
//
//	@Summary	Sales report
//	@Tags		reports
//	@Produce	json
//	@Security	BearerAuth
//	@Param		from	query		string	true	"first day, YYYY-MM-DD (Asia/Dhaka)"
//	@Param		to		query		string	true	"last day, YYYY-MM-DD, at most 366 days in all"
//	@Success	200		{object}	Sales
//	@Failure	400		{object}	httpx.ErrorResponse
//	@Failure	401		{object}	httpx.ErrorResponse
//	@Failure	403		{object}	httpx.ErrorResponse	"needs report:read"
//	@Router		/reports/sales [get]
func (h *Handler) sales(w http.ResponseWriter, r *http.Request) {
	from, ok := queryDate(w, r, "from")
	if !ok {
		return
	}
	to, ok := queryDate(w, r, "to")
	if !ok {
		return
	}
	switch {
	case from.After(to):
		httpx.Error(w, http.StatusBadRequest, "from must not be after to")
		return
	case to.Sub(from) >= MaxDays*24*time.Hour: // Dhaka has no summer time: a day is 24 h
		httpx.Error(w, http.StatusBadRequest, fmt.Sprintf("the range can be at most %d days", MaxDays))
		return
	}
	rep, err := h.svc.Sales(r.Context(), from, to)
	if err != nil {
		httpx.ServerError(w, r, err)
		return
	}
	if rep.Days == nil { // [] in JSON, not null: easier for the client
		rep.Days = []Day{}
	}
	if rep.TopProducts == nil {
		rep.TopProducts = []Product{}
	}
	httpx.JSON(w, http.StatusOK, rep)
}

// queryDate reads ?name=YYYY-MM-DD as 00:00 of that day in Dhaka. A missing
// or malformed date is a bad query: it answers 400 itself.
func queryDate(w http.ResponseWriter, r *http.Request, name string) (time.Time, bool) {
	d, err := time.ParseInLocation(time.DateOnly, r.URL.Query().Get(name), dhaka)
	if err != nil {
		httpx.Error(w, http.StatusBadRequest, name+" must be a date like 2026-12-01")
		return time.Time{}, false
	}
	return d, true
}
