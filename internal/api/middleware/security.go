package middleware

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/litegate/lite-gate/internal/logger"
	"github.com/redis/go-redis/v9"
)

// MaxBodySize limits request body size (default 1MB)
func MaxBodySize(maxBytes int64) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.ContentLength > maxBytes {
				http.Error(w, "Request body too large", http.StatusRequestEntityTooLarge)
				return
			}
			r.Body = http.MaxBytesReader(w, r.Body, maxBytes)
			next.ServeHTTP(w, r)
		})
	}
}

// RequireJSON ensures Content-Type is application/json for POST/PUT/PATCH requests
func RequireJSON(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost || r.Method == http.MethodPut || r.Method == http.MethodPatch {
			contentType := r.Header.Get("Content-Type")
			if contentType != "" && !strings.HasPrefix(contentType, "application/json") {
				http.Error(w, "Content-Type must be application/json", http.StatusUnsupportedMediaType)
				return
			}
		}
		next.ServeHTTP(w, r)
	})
}

// RateLimiter implements a simple in-memory rate limiter using token bucket algorithm
type RateLimiter struct {
	requests map[string]*bucket
	mu       sync.RWMutex
	rate     int           // requests per interval
	interval time.Duration // time window
}

type bucket struct {
	tokens    int
	lastReset time.Time
}

// NewRateLimiter creates a new rate limiter
// rate: number of requests allowed per interval
// interval: time window for the rate limit
func NewRateLimiter(rate int, interval time.Duration) *RateLimiter {
	rl := &RateLimiter{
		requests: make(map[string]*bucket),
		rate:     rate,
		interval: interval,
	}
	// Start cleanup goroutine
	go rl.cleanup()
	return rl
}

// Allow checks if a request from the given key is allowed
func (rl *RateLimiter) Allow(key string) bool {
	rl.mu.Lock()
	defer rl.mu.Unlock()

	now := time.Now()
	b, exists := rl.requests[key]

	if !exists || now.Sub(b.lastReset) >= rl.interval {
		rl.requests[key] = &bucket{
			tokens:    rl.rate - 1,
			lastReset: now,
		}
		return true
	}

	if b.tokens > 0 {
		b.tokens--
		return true
	}

	return false
}

// cleanup periodically removes old entries
func (rl *RateLimiter) cleanup() {
	ticker := time.NewTicker(5 * time.Minute)
	for range ticker.C {
		rl.mu.Lock()
		now := time.Now()
		for key, b := range rl.requests {
			if now.Sub(b.lastReset) > rl.interval*2 {
				delete(rl.requests, key)
			}
		}
		rl.mu.Unlock()
	}
}

// RateLimitMiddleware creates a rate limiting middleware
// Uses IP address as the key for rate limiting
func RateLimitMiddleware(limiter *RateLimiter) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// Use real IP (set by RealIP middleware) or RemoteAddr
			key := r.RemoteAddr
			if realIP := r.Header.Get("X-Real-IP"); realIP != "" {
				key = realIP
			}

			if !limiter.Allow(key) {
				logger.Warn("Rate limit exceeded", "ip", key, "path", r.URL.Path)
				w.Header().Set("Retry-After", "60")
				http.Error(w, "Rate limit exceeded", http.StatusTooManyRequests)
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}

// SDKRateLimitMiddleware creates a rate limiter specifically for SDK endpoints
// Uses SDK key as the rate limit key for fair per-client limiting
func SDKRateLimitMiddleware(limiter *RateLimiter) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// Use SDK key if present, otherwise fall back to IP
			key := r.Header.Get("X-SDK-Key")
			if key == "" {
				key = strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
			}
			if key == "" {
				key = r.RemoteAddr
			}

			if !limiter.Allow(key) {
				logger.Warn("SDK rate limit exceeded", "key", key[:min(len(key), 10)]+"...", "path", r.URL.Path)
				w.Header().Set("Retry-After", "60")
				http.Error(w, "Rate limit exceeded", http.StatusTooManyRequests)
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}

// RedisRateLimiter implements a distributed rate limiter using Redis.
// Uses a sliding window algorithm with Redis INCR and EXPIRE.
type RedisRateLimiter struct {
	client   *redis.Client
	rate     int           // requests allowed per interval
	interval time.Duration // time window
	prefix   string        // key prefix for namespacing
	fallback *RateLimiter  // fallback to in-memory if Redis unavailable
}

// NewRedisRateLimiter creates a new Redis-backed rate limiter.
// Falls back to in-memory rate limiting if Redis operations fail.
func NewRedisRateLimiter(client *redis.Client, rate int, interval time.Duration, prefix string) *RedisRateLimiter {
	return &RedisRateLimiter{
		client:   client,
		rate:     rate,
		interval: interval,
		prefix:   prefix,
		fallback: NewRateLimiter(rate, interval),
	}
}

// Allow checks if a request from the given key is allowed.
// Uses Redis INCR with TTL for atomic rate limiting across instances.
func (rl *RedisRateLimiter) Allow(key string) bool {
	if rl.client == nil {
		return rl.fallback.Allow(key)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()

	// Calculate the current window timestamp
	window := time.Now().Unix() / int64(rl.interval.Seconds())
	redisKey := fmt.Sprintf("ratelimit:%s:%s:%d", rl.prefix, key, window)

	// Increment the counter
	count, err := rl.client.Incr(ctx, redisKey).Result()
	if err != nil {
		// Fallback to in-memory rate limiter if Redis fails
		logger.Warn("Redis rate limiter failed, using fallback", "error", err)
		return rl.fallback.Allow(key)
	}

	// Set expiry on first request in this window
	if count == 1 {
		rl.client.Expire(ctx, redisKey, rl.interval*2)
	}

	return int(count) <= rl.rate
}

// RedisRateLimitMiddleware creates a rate limiting middleware using Redis.
// Uses IP address as the key for rate limiting.
func RedisRateLimitMiddleware(limiter *RedisRateLimiter) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// Use real IP (set by RealIP middleware) or RemoteAddr
			key := r.RemoteAddr
			if realIP := r.Header.Get("X-Real-IP"); realIP != "" {
				key = realIP
			}

			if !limiter.Allow(key) {
				logger.Warn("Rate limit exceeded (Redis)", "ip", key, "path", r.URL.Path)
				w.Header().Set("Retry-After", "60")
				http.Error(w, "Rate limit exceeded", http.StatusTooManyRequests)
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}

// SDKRedisRateLimitMiddleware creates a rate limiter for SDK endpoints using Redis.
// Uses SDK key as the rate limit key for fair per-client limiting.
func SDKRedisRateLimitMiddleware(limiter *RedisRateLimiter) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// Use SDK key if present, otherwise fall back to IP
			key := r.Header.Get("X-SDK-Key")
			if key == "" {
				key = strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
			}
			if key == "" {
				key = r.RemoteAddr
			}

			if !limiter.Allow(key) {
				logger.Warn("SDK rate limit exceeded (Redis)", "key", key[:min(len(key), 10)]+"...", "path", r.URL.Path)
				w.Header().Set("Retry-After", "60")
				http.Error(w, "Rate limit exceeded", http.StatusTooManyRequests)
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}
