package server

import (
	"context"
	"log/slog"
	"net/http"
	"sync/atomic"
	"time"

	"shopapi/internal/httpx"
)

// Health answers the two health checks (Lesson 25). It is a Module like
// the others.
//
// Checks are the services the API needs to do real work: "db" always,
// "redis" when REDIS_URL is set.
type Health struct {
	Checks   map[string]Pinger
	stopping atomic.Bool
}

// Stop makes /readyz answer 503 from now on. It is the first step of a
// shutdown: a load balancer that asks /readyz stops sending new requests
// here, while the ones in flight still finish.
func (h *Health) Stop() { h.stopping.Store(true) }

func (h *Health) Register(mux *http.ServeMux) {
	mux.HandleFunc("GET /healthz", h.live)
	mux.HandleFunc("GET /readyz", h.ready)
}

// live: "is the process alive?" It checks nothing else.
func (h *Health) live(w http.ResponseWriter, r *http.Request) {
	httpx.JSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

type readyResponse struct {
	Status string            `json:"status"`
	Checks map[string]string `json:"checks,omitempty"`
}

// ready: "can it do real work right now?" Every check must answer within
// 2 seconds. The answer says only ok or down; the reason goes to the log,
// not to whoever asks.
func (h *Health) ready(w http.ResponseWriter, r *http.Request) {
	if h.stopping.Load() {
		httpx.JSON(w, http.StatusServiceUnavailable, readyResponse{Status: "shutting down"})
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
	defer cancel()

	res, code := readyResponse{Status: "ok", Checks: map[string]string{}}, http.StatusOK
	for name, ping := range h.Checks {
		if err := ping(ctx); err != nil {
			slog.Warn("readiness check failed", "check", name, "err", err)
			res.Checks[name] = "down"
			res.Status, code = "unavailable", http.StatusServiceUnavailable
			continue
		}
		res.Checks[name] = "ok"
	}
	httpx.JSON(w, code, res)
}
