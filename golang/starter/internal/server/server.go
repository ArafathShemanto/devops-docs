// Package server builds the HTTP handler: the probes, every module's routes
// and the shared middleware.
package server

import (
	"context"
	"log/slog"
	"net/http"
	"sync/atomic"
	"time"

	"starter/internal/httpx"
)

// Pinger checks that the database answers, for example pool.Ping.
type Pinger func(ctx context.Context) error

// Module is anything that adds its own routes to the mux.
type Module interface {
	Register(mux *http.ServeMux)
}

// Server routes requests and tracks readiness for Kubernetes probes.
type Server struct {
	ping  Pinger
	ready atomic.Bool
	http.Handler
}

// New builds the router. hostname and version are sent on every response
// (X-Served-By, X-App-Version) so you can see which pod answered.
func New(ping Pinger, hostname, version string, modules ...Module) *Server {
	s := &Server{ping: ping}
	s.ready.Store(true)

	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", s.healthz)
	mux.HandleFunc("GET /readyz", s.readyz)
	for _, m := range modules {
		m.Register(mux)
	}

	s.Handler = httpx.LogRequests(httpx.ServerHeaders(hostname, version, mux))
	return s
}

// MarkNotReady makes /readyz fail so Kubernetes stops routing new traffic
// here before the server shuts down.
func (s *Server) MarkNotReady() {
	s.ready.Store(false)
}

// healthz is the liveness probe: it never checks dependencies, otherwise a
// database outage would make Kubernetes restart every healthy pod.
func (s *Server) healthz(w http.ResponseWriter, _ *http.Request) {
	httpx.JSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

// readyz is the readiness probe: ready only when not shutting down and the
// database answers.
func (s *Server) readyz(w http.ResponseWriter, r *http.Request) {
	if !s.ready.Load() {
		httpx.Error(w, http.StatusServiceUnavailable, "shutting down")
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
	defer cancel()
	if err := s.ping(ctx); err != nil {
		slog.Warn("readiness check failed", "err", err)
		httpx.Error(w, http.StatusServiceUnavailable, "database unavailable")
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]string{"status": "ok"})
}
