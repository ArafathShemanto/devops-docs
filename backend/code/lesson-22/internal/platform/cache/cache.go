// Package cache keeps answers for a short time, so the same question
// doesn't go to the database again and again (Lesson 21). Memory lives in
// this process; Redis is shared by every copy of the app.
package cache

import (
	"context"
	"errors"
	"time"
)

// ErrMiss: the key is not there (never set, or its time ran out).
var ErrMiss = errors.New("cache miss")

type Cache interface {
	Get(ctx context.Context, key string) ([]byte, error)
	Set(ctx context.Context, key string, value []byte, ttl time.Duration) error
	// Incr adds 1 to a counter (a missing one is 0) that never expires.
	Incr(ctx context.Context, key string) (int64, error)
}
