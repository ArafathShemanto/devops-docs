// Package server builds the app's HTTP handler from its modules.
package server

import (
	"context"
	"log/slog"
	"net/http"
	"time"

	"shopapi/internal/httpx"
)

// Module is a part of the app (auth, product, order, ...) that adds its own
// routes. Every module has a Register method, so server needs to know nothing
// else about it.
type Module interface {
	Register(mux *http.ServeMux)
}

// Pinger checks that the database answers.
type Pinger func(ctx context.Context) error

// New makes the router: the two health checks plus every module's routes,
// wrapped in the middleware every request goes through, outside in:
//
//	SecurityHeaders -> RequestID -> LogRequests -> Recover -> RealIP -> perIP -> CORS -> JSONMuxErrors -> router -> handler
//
// corsOrigins are the websites whose pages may call the API from a browser.
// trustProxy and perIP are the caller's address and the limit for every
// request (Lesson 22). hsts turns on Strict-Transport-Security (Lesson 24).
func New(ping Pinger, corsOrigins []string, trustProxy, hsts bool, perIP func(http.Handler) http.Handler, modules ...Module) http.Handler {
	mux := http.NewServeMux()

	// healthz: "is the process alive?" It checks nothing else.
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		httpx.JSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})

	// readyz: "can it do real work right now?" Yes only if the database
	// answers within 2 seconds.
	mux.HandleFunc("GET /readyz", func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
		defer cancel()
		if err := ping(ctx); err != nil {
			slog.Warn("readiness check failed", "err", err)
			httpx.Error(w, http.StatusServiceUnavailable, "database unavailable")
			return
		}
		httpx.JSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})

	for _, m := range modules {
		m.Register(mux)
	}

	var h http.Handler = mux
	h = httpx.JSONMuxErrors(h)
	h = httpx.CORS(corsOrigins)(h) // before the router: it answers OPTIONS itself
	h = perIP(h)                   // too many requests from one address: 429
	h = httpx.RealIP(trustProxy)(h)
	h = httpx.Recover(h)
	h = httpx.LogRequests(h)
	h = httpx.RequestID(h)
	h = httpx.SecurityHeaders(hsts)(h) // outermost: every answer gets them, 404 and 429 too
	return h
}
