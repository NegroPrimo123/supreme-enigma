package middleware

import (
	"context"
	"fmt"
	"net/http"
	"sync"
	"time"

	"github.com/labstack/echo/v4"
	"github.com/redis/go-redis/v9"
)

type RateLimiter struct {
	redisClient *redis.Client
	requests    map[string][]time.Time
	mu          sync.RWMutex
	limit       int
	window      time.Duration
	useRedis    bool
}

func NewRateLimiter(redisClient *redis.Client, limit int, window time.Duration) *RateLimiter {
	return &RateLimiter{
		redisClient: redisClient,
		requests:    make(map[string][]time.Time),
		limit:       limit,
		window:      window,
		useRedis:    redisClient != nil,
	}
}

func (r *RateLimiter) Allow(key string) bool {
	if r.useRedis {
		return r.allowRedis(key)
	}
	return r.allowMemory(key)
}

func (r *RateLimiter) allowRedis(key string) bool {
	ctx := context.Background()
	now := time.Now().Unix()
	windowStart := now - int64(r.window.Seconds())

	// Use Redis sorted set for rate limiting
	member := fmt.Sprintf("%s:%d", key, now)
	pipe := r.redisClient.Pipeline()

	// Add current request
	pipe.ZAdd(ctx, key, redis.Z{
		Score:  float64(now),
		Member: member,
	})

	// Remove old entries - convert to string
	pipe.ZRemRangeByScore(ctx, key, "0", fmt.Sprintf("%d", windowStart))

	// Count requests in window
	pipe.ZCount(ctx, key, "-inf", "+inf")

	cmders, err := pipe.Exec(ctx)
	if err != nil {
		return true // Allow on error
	}

	count := cmders[2].(*redis.IntCmd).Val()

	// Set expiration on the key
	r.redisClient.Expire(ctx, key, r.window)

	return count <= int64(r.limit)
}

func (r *RateLimiter) allowMemory(key string) bool {
	r.mu.Lock()
	defer r.mu.Unlock()

	now := time.Now()
	requests, exists := r.requests[key]
	if !exists {
		r.requests[key] = []time.Time{now}
		return true
	}

	// Clean old requests
	cutoff := now.Add(-r.window)
	valid := make([]time.Time, 0, len(requests))
	for _, req := range requests {
		if req.After(cutoff) {
			valid = append(valid, req)
		}
	}

	if len(valid) >= r.limit {
		return false
	}

	valid = append(valid, now)
	r.requests[key] = valid
	return true
}

func RateLimitMiddleware(limiter *RateLimiter) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			// Use IP address as key
			key := c.RealIP()

			if !limiter.Allow(key) {
				return c.JSON(http.StatusTooManyRequests, map[string]string{
					"error": "too many requests, please try again later",
				})
			}

			return next(c)
		}
	}
}
