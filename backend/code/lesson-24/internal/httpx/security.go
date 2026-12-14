package httpx

import (
	"net/http"
	"strings"
)

// SecurityHeaders adds headers that tell browsers to be careful with our
// answers. The API sends JSON (and images), never web pages, so the
// strictest settings cost nothing: no scripts, no frames, no guessing.
//
// hsts (HSTS_ENABLED) is for when the API is reached over HTTPS only: the
// browser then refuses plain http for this host for a year. Leave it off
// on localhost; browsers ignore it over http anyway.
func SecurityHeaders(hsts bool) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			h := w.Header()
			h.Set("X-Content-Type-Options", "nosniff") // use our Content-Type, never guess
			h.Set("X-Frame-Options", "DENY")           // no page may show us inside a frame
			h.Set("Referrer-Policy", "no-referrer")    // links don't leak our URLs
			h.Set("Cross-Origin-Opener-Policy", "same-origin")
			// Nothing may load or run, and nobody may frame us. Not for the
			// API docs page (/docs/, Lesson 26): it is HTML with scripts.
			if !strings.HasPrefix(r.URL.Path, "/docs/") {
				h.Set("Content-Security-Policy", "default-src 'none'; frame-ancestors 'none'")
			}
			if hsts {
				h.Set("Strict-Transport-Security", "max-age=31536000; includeSubDomains")
			}
			next.ServeHTTP(w, r)
		})
	}
}
