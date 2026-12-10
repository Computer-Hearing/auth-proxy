package ratelimit

import (
	"context"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

type Limiter struct {
	rdb    *redis.Client
	limit  int64
	window time.Duration
}

func New(rdb *redis.Client, limit int64, window time.Duration) *Limiter {
	return &Limiter{rdb: rdb, limit: limit, window: window}
}

// Allow increments key and reports whether the request is within the limit.
// On the first hit it sets the expiry, so counters do not live forever.
func (l *Limiter) Allow(ctx context.Context, key string) (bool, error) {
	fullKey := "auth:ratelimit:" + key
	n, err := l.rdb.Incr(ctx, fullKey).Result()
	if err != nil {
		return false, fmt.Errorf("increment rate limit: %w", err)
	}
	if n == 1 {
		if err := l.rdb.Expire(ctx, fullKey, l.window).Err(); err != nil {
			return false, fmt.Errorf("expire rate limit: %w", err)
		}
	}
	return n <= l.limit, nil
}

func (l *Limiter) Reset(ctx context.Context, keys ...string) {
	if len(keys) == 0 {
		return
	}
	full := make([]string, 0, len(keys))
	for _, key := range keys {
		full = append(full, "auth:ratelimit:"+key)
	}
	_ = l.rdb.Del(ctx, full...).Err()
}
