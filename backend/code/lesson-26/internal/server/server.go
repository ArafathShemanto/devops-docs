// Package server builds the app's HTTP handler from its modules.
package server

import (
	"context"
	"net/http"

	"shopapi/internal/httpx"
	"shopapi/internal/platform/metrics"
)

// Module is a part of the app (auth, product, order, ...) that adds its own
// routes. Every module has a Register method, so server needs to know nothing
// else about it.
type Module interface {
	Register(mux *http.ServeMux)
}

// Pinger checks that a service the API needs (the database, Redis) answers.
type Pinger func(ctx context.Context) error

// New makes the router from every module's routes (the health checks are
// the Health module), wrapped in the middleware every request goes
// through, outside in:
//
//	SecurityHeaders -> RequestID -> LogRequests -> Recover -> RealIP -> perIP -> CORS -> JSONMuxErrors -> metrics -> router -> handler
//
// corsOrigins are the websites whose pages may call the API from a browser.
// trustProxy and perIP are the caller's address and the limit for every
// request (Lesson 22). hsts turns on Strict-Transport-Security (Lesson 24).
func New(corsOrigins []string, trustProxy, hsts bool, perIP func(http.Handler) http.Handler, modules ...Module) http.Handler {
	mux := http.NewServeMux()
	for _, m := range modules {
		m.Register(mux)
	}

	var h http.Handler = mux
	h = metrics.Middleware(h) // right on the router: only here r.Pattern is set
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
