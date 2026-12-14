package httpx

import (
	"fmt"
	"log/slog"
	"net/http"
	"runtime/debug"
	"strings"
	"time"
)

// Middleware wraps one route, for example to require a login (Lesson 7).
type Middleware func(http.HandlerFunc) http.HandlerFunc

// statusRecorder remembers the status a handler sent, for the log.
type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (r *statusRecorder) WriteHeader(status int) {
	r.status = status
	r.ResponseWriter.WriteHeader(status)
}

// LogRequests writes one JSON log line per request. The health checks are
// logged at debug level, which is hidden by default, so they don't flood
// the log.
func LogRequests(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		rec := &statusRecorder{ResponseWriter: w, status: http.StatusOK}
		next.ServeHTTP(rec, r)

		level := slog.LevelInfo
		if r.URL.Path == "/healthz" || r.URL.Path == "/readyz" {
			level = slog.LevelDebug
		}
		slog.Log(r.Context(), level, "request",
			"request_id", RequestIDFrom(r.Context()),
			"method", r.Method,
			"path", r.URL.Path,
			"status", rec.status,
			"duration_ms", float64(time.Since(start).Microseconds())/1000,
		)
	})
}

// Recover turns a panic in a handler into a 500 with the request id, and
// logs the panic with its stack. Without it, one bad request would drop the
// connection with no answer at all.
func Recover(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			v := recover()
			if v == nil {
				return
			}
			if v == http.ErrAbortHandler { // the server's own "stop now" signal
				panic(v)
			}
			id := RequestIDFrom(r.Context())
			slog.Error("panic", "request_id", id, "panic", fmt.Sprint(v), "stack", string(debug.Stack()))
			JSON(w, http.StatusInternalServerError, ErrorResponse{Error: "internal server error", RequestID: id})
		}()
		next.ServeHTTP(w, r)
	})
}

// JSONMuxErrors turns the router's own plain-text 404 and 405 answers into
// the API's JSON error shape. Answers from handlers pass through untouched.
func JSONMuxErrors(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		next.ServeHTTP(&muxErrorWriter{ResponseWriter: w}, r)
	})
}

type muxErrorWriter struct {
	http.ResponseWriter
	replaced bool
}

func (m *muxErrorWriter) WriteHeader(status int) {
	isMuxText := strings.HasPrefix(m.Header().Get("Content-Type"), "text/plain")
	if isMuxText && (status == http.StatusNotFound || status == http.StatusMethodNotAllowed) {
		m.replaced = true
		msg := "route not found"
		if status == http.StatusMethodNotAllowed {
			msg = "method not allowed" // the Allow header stays
		}
		JSON(m.ResponseWriter, status, ErrorResponse{Error: msg})
		return
	}
	m.ResponseWriter.WriteHeader(status)
}

func (m *muxErrorWriter) Write(b []byte) (int, error) {
	if m.replaced { // drop the router's "404 page not found" text
		return len(b), nil
	}
	return m.ResponseWriter.Write(b)
}
