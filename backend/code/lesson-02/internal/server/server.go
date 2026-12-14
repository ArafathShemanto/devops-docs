// Package server builds the app's HTTP handler from its modules.
package server

import (
	"net/http"

	"shopapi/internal/httpx"
)

// Module is a part of the app (auth, product, order, ...) that adds its own
// routes. Every module has a Register method, so server needs to know nothing
// else about it.
type Module interface {
	Register(mux *http.ServeMux)
}

// New makes the router: the health check plus every module's routes.
func New(modules ...Module) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		httpx.JSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})
	for _, m := range modules {
		m.Register(mux)
	}
	return mux
}
