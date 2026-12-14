// Package httpx holds the HTTP helpers every module shares: JSON responses,
// the error format, reading a request body and the middleware.
package httpx

import (
	"encoding/json"
	"log/slog"
	"net/http"
)

const maxBodyBytes = 64 << 10 // 64 KiB is plenty for any JSON body here

// JSON writes v as a JSON response with the given status.
func JSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		slog.Error("write response", "err", err)
	}
}

// ErrorResponse is the body of every error the API sends:
//
//	{"error": "email must be a valid email address", "fields": {"email": "..."}}
//
// Fields is only there for 422 (one message per bad field), RequestID only
// for 500 (so a user can tell you which log line is theirs).
type ErrorResponse struct {
	Error     string            `json:"error"`
	Fields    map[string]string `json:"fields,omitempty"`
	RequestID string            `json:"request_id,omitempty"`
}

// Error sends {"error": msg}. Only for messages that are safe to show users.
func Error(w http.ResponseWriter, status int, msg string) {
	JSON(w, status, ErrorResponse{Error: msg})
}

// ServerError logs the real cause and sends a generic 500 with the request
// id. The client never sees the cause: it may hold table names, file paths
// or worse.
func ServerError(w http.ResponseWriter, r *http.Request, err error) {
	id := RequestIDFrom(r.Context())
	slog.Error("request failed", "request_id", id, "method", r.Method, "path", r.URL.Path, "err", err)
	JSON(w, http.StatusInternalServerError, ErrorResponse{Error: "internal server error", RequestID: id})
}

// Decode reads a JSON body into v. The body may be at most 64 KiB and may
// only hold fields v knows. On a bad body it answers 400 itself and returns
// false, so a handler just writes: if !httpx.Decode(w, r, &req) { return }
func Decode(w http.ResponseWriter, r *http.Request, v any) bool {
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxBodyBytes))
	dec.DisallowUnknownFields()
	if err := dec.Decode(v); err != nil {
		Error(w, http.StatusBadRequest, "invalid JSON body")
		return false
	}
	return true
}
