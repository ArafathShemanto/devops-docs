package product

import (
	"context"
	"crypto/sha1"
	"errors"
	"fmt"
	"log/slog"
	"net/http"

	"shopapi/internal/platform/cache"
)

// The public product list is read far more often than it changes, so its
// answers are kept in the cache for a while (Lesson 21).
//
// Every key has a version in it: products:v3:<hash>. A product write
// raises products:ver to 4, and from then on lists look for
// products:v4:..., so every old answer is out at once. Nobody has to find
// and delete them; they expire on their own after CACHE_TTL.
const versionKey = "products:ver"

// listKey names one answer: the version plus a hash of what was asked.
// What was asked is the parsed filter and page, not the raw URL, so made-up
// parameters (?x=1, ?x=2, ...) can't fill the cache with copies. "" means
// the cache didn't answer: then the list skips it.
func (s *Service) listKey(ctx context.Context, asked string) string {
	ver, err := s.cache.Get(ctx, versionKey)
	if errors.Is(err, cache.ErrMiss) {
		ver, err = []byte("0"), nil // no product changed yet
	}
	if err != nil {
		slog.Warn("cache unavailable, reading the database", "err", err)
		return ""
	}
	return fmt.Sprintf("products:v%s:%x", ver, sha1.Sum([]byte(asked)))
}

// cachedList returns a kept answer, if there is one.
func (s *Service) cachedList(ctx context.Context, key string) ([]byte, bool) {
	if key == "" {
		return nil, false
	}
	body, err := s.cache.Get(ctx, key)
	if err != nil && !errors.Is(err, cache.ErrMiss) {
		slog.Warn("cache unavailable, reading the database", "err", err)
	}
	return body, err == nil
}

// keepList keeps an answer for CACHE_TTL. A cache error is only logged:
// the user already has the answer from the database.
func (s *Service) keepList(ctx context.Context, key string, body []byte) {
	if key == "" {
		return
	}
	if err := s.cache.Set(ctx, key, body, s.ttl); err != nil {
		slog.Warn("cache: could not keep the product list", "err", err)
	}
}

// changed runs after every product write: it puts every kept list out of
// date at once. If the cache doesn't answer, old lists live on until
// their TTL ends.
func (s *Service) changed(ctx context.Context) {
	if _, err := s.cache.Incr(ctx, versionKey); err != nil {
		slog.Warn("cache: could not drop old product lists", "err", err)
	}
}

// writeList sends a list answer that is already JSON. X-Cache says where
// it came from: HIT (the cache), MISS (the database, now kept) or BYPASS
// (a manager's list, never kept).
func writeList(w http.ResponseWriter, from string, body []byte) {
	w.Header().Set("X-Cache", from)
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write(body)
}
