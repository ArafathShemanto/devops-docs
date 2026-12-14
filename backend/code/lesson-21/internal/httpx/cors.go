package httpx

import "net/http"

// CORS lets web pages from the given origins call the API from a browser.
//
// Before most cross-site requests a browser first asks (a "preflight",
// method OPTIONS): "may http://localhost:3000 send POST with an
// Authorization header?" The answer is in headers. Requests with no Origin
// header (curl, mobile apps, other servers) don't come from a web page, so
// CORS has nothing to say about them.
func CORS(origins []string) func(http.Handler) http.Handler {
	allowed := make(map[string]bool, len(origins))
	for _, o := range origins {
		allowed[o] = true
	}
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// The answer depends on Origin, so caches must keep one per origin.
			w.Header().Add("Vary", "Origin")
			origin := r.Header.Get("Origin")
			if origin == "" {
				next.ServeHTTP(w, r)
				return
			}

			preflight := r.Method == http.MethodOptions && r.Header.Get("Access-Control-Request-Method") != ""
			if !allowed[origin] {
				if preflight {
					Error(w, http.StatusForbidden, "origin not allowed")
					return
				}
				// No CORS headers: the browser hides the answer from the page.
				// The request itself still runs! That is why cookie routes
				// check Origin themselves (auth, Lesson 10).
				next.ServeHTTP(w, r)
				return
			}

			h := w.Header()
			h.Set("Access-Control-Allow-Origin", origin)
			h.Set("Access-Control-Allow-Credentials", "true") // the page may send cookies
			if preflight {
				h.Set("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE")
				h.Set("Access-Control-Allow-Headers", "Authorization, Content-Type, Idempotency-Key, X-Request-ID")
				h.Set("Access-Control-Max-Age", "600") // ask again after 10 minutes
				w.WriteHeader(http.StatusNoContent)
				return
			}
			h.Set("Access-Control-Expose-Headers", "X-Request-ID") // let the page read it
			next.ServeHTTP(w, r)
		})
	}
}
