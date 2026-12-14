// Package info is the smallest possible module: one route that says what is
// running. Every bigger module later has the same handler + routes shape.
package info

import (
	"net/http"
	"runtime"

	"shopapi/internal/httpx"
)

// Handler answers the info route. It gets what it needs (the environment
// name) from main, instead of reading settings itself.
type Handler struct {
	env string
}

func NewHandler(env string) *Handler {
	return &Handler{env: env}
}

type infoResponse struct {
	Name string `json:"name"`
	Env  string `json:"env"`
	Go   string `json:"go"`
}

// get: GET /api/v1/info
//
//	@Summary	The API's name, environment and Go version
//	@Tags		info
//	@Produce	json
//	@Success	200	{object}	infoResponse
//	@Router		/info [get]
func (h *Handler) get(w http.ResponseWriter, r *http.Request) {
	httpx.JSON(w, http.StatusOK, infoResponse{Name: "shopapi", Env: h.env, Go: runtime.Version()})
}
