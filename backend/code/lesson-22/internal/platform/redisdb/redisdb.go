// Package redisdb opens Redis. Redis is optional in this app: without it
// the cache (Lesson 21) and the rate limits (Lesson 22) live in memory.
package redisdb

import (
	"context"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

// Connect opens Redis from a URL like redis://localhost:6379/0 and checks
// that it answers.
func Connect(ctx context.Context, url string) (*redis.Client, error) {
	opt, err := redis.ParseURL(url)
	if err != nil {
		return nil, fmt.Errorf("REDIS_URL: %w", err)
	}
	// Redis for Windows is version 3.0. It only speaks the old protocol
	// (RESP2) and doesn't know CLIENT SETINFO. New servers accept both
	// settings too.
	opt.Protocol = 2
	opt.DisableIdentity = true
	// Redis only makes things faster. When it is down, fail at once and
	// let the database answer, instead of waiting and trying again.
	opt.DialTimeout = 500 * time.Millisecond
	opt.ReadTimeout = 500 * time.Millisecond
	opt.WriteTimeout = 500 * time.Millisecond
	opt.MaxRetries = -1

	rdb := redis.NewClient(opt)
	ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	if err := rdb.Ping(ctx).Err(); err != nil {
		rdb.Close()
		return nil, fmt.Errorf("redis %s: %w", opt.Addr, err)
	}
	return rdb, nil
}
