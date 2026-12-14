package httpx

import (
	"context"
	"net"
	"net/http"
	"strings"
)

const clientIPKey ctxKey = 1

// RealIP finds out who is calling, once per request; ClientIP reads it.
//
// Without a proxy the caller is the other end of the connection
// (RemoteAddr). Behind a proxy (nginx, a load balancer) every request
// comes from the proxy, and the proxy adds the caller's address to the
// end of X-Forwarded-For. Without a proxy that header is only text the
// caller typed, so it is read only when trustProxy (TRUST_PROXY=true).
func RealIP(trustProxy bool) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			ip := remoteIP(r)
			if v := r.Header.Values("X-Forwarded-For"); trustProxy && len(v) > 0 {
				parts := strings.Split(v[len(v)-1], ",")
				ip = strings.TrimSpace(parts[len(parts)-1]) // the one our proxy added
			}
			ctx := context.WithValue(r.Context(), clientIPKey, ip)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

// ClientIP is the caller's address that RealIP found.
func ClientIP(r *http.Request) string {
	if ip, ok := r.Context().Value(clientIPKey).(string); ok {
		return ip
	}
	return remoteIP(r)
}

// remoteIP is the other end of the connection, without the port.
func remoteIP(r *http.Request) string {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}
