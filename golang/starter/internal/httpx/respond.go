// Package httpx holds the HTTP helpers every module shares: JSON responses,
// the error format, body decoding and middleware.
package httpx

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"strconv"
)

const maxBodyBytes = 64 << 10 // 64 KiB is plenty for any request here

// JSON writes v as a JSON response with the given status.
func JSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		slog.Error("write response", "err", err)
	}
}

// ErrorResponse is the body of every error. Fields is only set for 422:
// one message per invalid field.
type ErrorResponse struct {
	Error  string            `json:"error" example:"task not found: id 9"`
	Fields map[string]string `json:"fields,omitempty"`
}

// Error sends {"error": msg}. Only use it for messages safe to show users.
func Error(w http.ResponseWriter, status int, msg string) {
	JSON(w, status, ErrorResponse{Error: msg})
}

// ServerError logs the real cause and returns a generic 500.
func ServerError(w http.ResponseWriter, r *http.Request, err error) {
	slog.Error("request failed", "method", r.Method, "path", r.URL.Path, "err", err)
	Error(w, http.StatusInternalServerError, "internal server error")
}

// Decode reads a size-limited JSON body that may only contain known fields.
// It answers 400 itself and returns false when the body is invalid.
func Decode(w http.ResponseWriter, r *http.Request, v any) bool {
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxBodyBytes))
	dec.DisallowUnknownFields()
	if err := dec.Decode(v); err != nil {
		Error(w, http.StatusBadRequest, "invalid JSON body")
		return false
	}
	return true
}

// PathID parses the {id} path value, answering 400 when it is not a
// positive number.
func PathID(w http.ResponseWriter, r *http.Request) (int64, bool) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		Error(w, http.StatusBadRequest, "id must be a positive number")
		return 0, false
	}
	return id, true
}
