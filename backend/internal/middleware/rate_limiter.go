package middleware

import (
	"sync"
	"time"

	"perizinan-backend/internal/config"

	"github.com/gofiber/fiber/v2"
)

// RateLimiter implements a simple in-memory rate limiter
type RateLimiter struct {
	requests map[string][]time.Time
	mu       sync.Mutex
	max      int
	window   time.Duration
}

func NewRateLimiter(max int, window time.Duration) *RateLimiter {
	// Cleanup goroutine
	limiter := &RateLimiter{
		requests: make(map[string][]time.Time),
		max:      max,
		window:   window,
	}
	go limiter.cleanup()
	return limiter
}

// Allow checks if a request is allowed for the given key
func (rl *RateLimiter) Allow(key string) bool {
	rl.mu.Lock()
	defer rl.mu.Unlock()

	now := time.Now()
	timestamps, exists := rl.requests[key]

	if !exists {
		rl.requests[key] = []time.Time{now}
		return true
	}

	// Remove old requests outside the window
	cutoff := now.Add(-rl.window)
	var validTimestamps []time.Time
	for _, ts := range timestamps {
		if ts.After(cutoff) {
			validTimestamps = append(validTimestamps, ts)
		}
	}

	if len(validTimestamps) >= rl.max {
		return false
	}

	validTimestamps = append(validTimestamps, now)
	rl.requests[key] = validTimestamps
	return true
}

// cleanup periodically removes old entries
func (rl *RateLimiter) cleanup() {
	for {
		time.Sleep(time.Minute)
		rl.mu.Lock()
		now := time.Now()
		for key, timestamps := range rl.requests {
			cutoff := now.Add(-time.Hour)
			hasRecent := false
			for _, ts := range timestamps {
				if ts.After(cutoff) {
					hasRecent = true
					break
				}
			}
			if !hasRecent {
				delete(rl.requests, key)
			}
		}
		rl.mu.Unlock()
	}
}

// AuthRateLimiter creates a rate limiter for auth endpoints
func AuthRateLimiter(cfg *config.Config) *RateLimiter {
	return NewRateLimiter(cfg.RateLimiter.AuthRateLimit, cfg.RateLimiter.WindowDuration)
}

// UploadRateLimiter creates a rate limiter for upload endpoints
func UploadRateLimiter(cfg *config.Config) *RateLimiter {
	return NewRateLimiter(cfg.RateLimiter.UploadRateLimit, cfg.RateLimiter.WindowDuration)
}

// RateLimitMiddleware creates a rate limiting middleware
func RateLimitMiddleware(limiter *RateLimiter) fiber.Handler {
	return func(c *fiber.Ctx) error {
		key := c.IP() // Can also use c.Locals("user_id") for per-user limiting

		if !limiter.Allow(key) {
			return c.Status(fiber.StatusTooManyRequests).JSON(fiber.Map{
				"success": false,
				"message": "Too many requests. Please try again later.",
			})
		}

		return c.Next()
	}
}
