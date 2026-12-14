// Package ratelimit counts requests per key in fixed windows (Lesson 22):
// at most limit requests per window, then the count starts again. A key is
// who is counted, like "rl:ip:127.0.0.1" or "rl:login:email:a@b.c".
package ratelimit

import (
	"context"
	"fmt"
	"log/slog"
	"math"
	"net/http"
	"strconv"
	"time"

	"shopapi/internal/httpx"
)

type Result struct {
	Allowed    bool
	Remaining  int           // requests left in this window
	RetryAfter time.Duration // until this window ends
}

type Limiter interface {
	// Allow counts one more request for key and says whether it may go on.
	Allow(ctx context.Context, key string, limit int, window time.Duration) (Result, error)
	// Reset forgets key's count.
	Reset(ctx context.Context, key string) error
}

// Off lets everything through: for a load test from one PC (cmd/rush),
// where every "customer" has the same address. Never in prod.
type Off struct{}

func (Off) Allow(_ context.Context, _ string, limit int, _ time.Duration) (Result, error) {
	return Result{Allowed: true, Remaining: limit}, nil
}

func (Off) Reset(context.Context, string) error { return nil }

func result(count int64, limit int, left time.Duration) Result {
	return Result{Allowed: count <= int64(limit), Remaining: max(limit-int(count), 0), RetryAfter: left}
}

// Check counts one request for key. Over the limit, it answers 429 itself
// and returns false. If the limiter fails (Redis down), the request goes
// through: a broken limiter must not lock everyone out of the shop.
func Check(w http.ResponseWriter, r *http.Request, l Limiter, key string, limit int, window time.Duration) bool {
	res, err := l.Allow(r.Context(), key, limit, window)
	if err != nil {
		slog.Warn("rate limit unavailable, letting the request through", "err", err)
		return true
	}
	if !res.Allowed {
		TooMany(w, res)
		return false
	}
	return true
}

// TooMany answers 429 and says, in whole seconds, when to try again.
func TooMany(w http.ResponseWriter, res Result) {
	secs := max(int(math.Ceil(res.RetryAfter.Seconds())), 1)
	w.Header().Set("Retry-After", strconv.Itoa(secs))
	w.Header().Set("X-RateLimit-Remaining", "0")
	httpx.Error(w, http.StatusTooManyRequests, fmt.Sprintf("too many requests, try again in %d seconds", secs))
}

// PerIP limits every request by the caller's address.
func PerIP(l Limiter, limit int, window time.Duration) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if !Check(w, r, l, "rl:ip:"+httpx.ClientIP(r), limit, window) {
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}
