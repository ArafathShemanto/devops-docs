package ratelimit

import (
	"context"
	"time"

	"github.com/redis/go-redis/v9"
)

// fixedWindow runs inside Redis as one step: count the request, and on the
// first one start the window's clock. As two separate commands (INCR, then
// EXPIRE), an app that died in between would leave a key with no expiry,
// and its user would be locked out forever.
var fixedWindow = redis.NewScript(`
local n = redis.call("INCR", KEYS[1])
if n == 1 then
  redis.call("PEXPIRE", KEYS[1], ARGV[1])
end
return {n, redis.call("PTTL", KEYS[1])}
`)

// Redis counts in Redis: every copy of the app shares the counts, and they
// live through an app restart.
type Redis struct {
	C *redis.Client
}

func (r Redis) Allow(ctx context.Context, key string, limit int, window time.Duration) (Result, error) {
	v, err := fixedWindow.Run(ctx, r.C, []string{key}, window.Milliseconds()).Int64Slice()
	if err != nil {
		return Result{}, err
	}
	return result(v[0], limit, time.Duration(v[1])*time.Millisecond), nil
}

func (r Redis) Reset(ctx context.Context, key string) error {
	return r.C.Del(ctx, key).Err()
}
