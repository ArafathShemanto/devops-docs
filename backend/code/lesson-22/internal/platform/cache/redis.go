package cache

import (
	"context"
	"errors"
	"time"

	"github.com/redis/go-redis/v9"
)

// Redis is a cache in a Redis server: every copy of the app sees the same
// keys, and they live through an app restart.
type Redis struct {
	C *redis.Client
}

func (r Redis) Get(ctx context.Context, key string) ([]byte, error) {
	b, err := r.C.Get(ctx, key).Bytes()
	if errors.Is(err, redis.Nil) { // Redis says "no such key"
		return nil, ErrMiss
	}
	return b, err
}

// Set is SET key value EX ttl: Redis deletes the key when the time is up.
func (r Redis) Set(ctx context.Context, key string, value []byte, ttl time.Duration) error {
	return r.C.Set(ctx, key, value, ttl).Err()
}

// Incr is INCR: one step inside Redis, so two app copies adding at the
// same moment both count.
func (r Redis) Incr(ctx context.Context, key string) (int64, error) {
	return r.C.Incr(ctx, key).Result()
}
