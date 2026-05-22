package middleware

import (
	"context"
	"net/http"
	"time"

	"github.com/redis/go-redis/v9"
	"golang.org/x/time/rate"
)

// RateLimiter implements a two-tier rate limiter:
//  1. Local token bucket (low-latency pre-filter).
//  2. Redis-based sliding-window counter (per-IP / per-user).
type RateLimiter struct {
	localLim *rate.Limiter
	rdb      *redis.Client
	burst    int
	window   time.Duration
}

// NewRateLimiter creates a new RateLimiter.
func NewRateLimiter(requestsPerSecond, burst int, rdb *redis.Client) *RateLimiter {
	return &RateLimiter{
		localLim: rate.NewLimiter(rate.Limit(requestsPerSecond), burst),
		rdb:      rdb,
		burst:    burst,
		window:   time.Second,
	}
}

// HTTPRateLimit wraps an http.Handler with rate limiting using local token bucket + Redis sliding window.
func (rl *RateLimiter) HTTPRateLimit(handler http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !rl.localLim.Allow() {
			http.Error(w, "rate limit exceeded", http.StatusTooManyRequests)
			return
		}
		key := "rl:" + r.RemoteAddr
		allowed, err := rl.redisAllow(r.Context(), key)
		if err == nil && !allowed {
			http.Error(w, "rate limit exceeded", http.StatusTooManyRequests)
			return
		}
		handler.ServeHTTP(w, r)
	})
}

// HTTPHandlerFunc is like HTTPRateLimit but for http.HandlerFunc.
func (rl *RateLimiter) HTTPHandlerFunc(fn http.HandlerFunc) http.Handler {
	return rl.HTTPRateLimit(fn)
}

// redisAllow uses a Redis sorted-set sliding-window counter.
func (rl *RateLimiter) redisAllow(ctx context.Context, key string) (bool, error) {
	now := time.Now().UnixMilli()
	windowStart := now - rl.window.Milliseconds()

	const script = `
		redis.call("ZREMRANGEBYSCORE", KEYS[1], "-inf", ARGV[1])
		local count = redis.call("ZCARD", KEYS[1])
		if tonumber(count) >= tonumber(ARGV[2]) then
			return 0
		end
		redis.call("ZADD", KEYS[1], ARGV[3], ARGV[3])
		redis.call("EXPIRE", KEYS[1], ARGV[4])
		return 1
	`
	res, err := rl.rdb.Eval(ctx, script, []string{key},
		windowStart,
		rl.burst,
		now,
		int(rl.window.Seconds())+1,
	).Result()
	if err != nil {
		return true, nil
	}
	allowed, ok := res.(int64)
	if !ok {
		return true, nil
	}
	return allowed == 1, nil
}