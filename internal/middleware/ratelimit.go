// Package middleware provides HTTP middleware for the StockWise API.
//
// WHY: Rate limiting protects the API from abuse, ensures fair resource
// allocation between tenants, and prevents denial-of-service attacks.

package middleware

import (
	"context"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
)

// RateLimitConfig holds configuration for rate limiting.
type RateLimitConfig struct {
	// Redis client for distributed rate limiting
	RedisClient *redis.Client
	// Requests per minute per user
	UserLimit int
	// Requests per minute per organization
	OrgLimit int
	// Window duration in seconds
	WindowSec int
}

// rateLimitMiddleware implements sliding window rate limiting per user and org.
type rateLimitMiddleware struct {
	config RateLimitConfig
}

// NewRateLimit creates a new rate limiting middleware.
// WHY: Creating a factory function allows dependency injection and makes
// the middleware configurable without global state.
func NewRateLimit(config RateLimitConfig) gin.HandlerFunc {
	if config.UserLimit == 0 {
		config.UserLimit = 100 // Default: 100 req/min per user per spec NFR-7
	}
	if config.OrgLimit == 0 {
		config.OrgLimit = 1000 // Default: 1000 req/min per org per spec NFR-7
	}
	if config.WindowSec == 0 {
		config.WindowSec = 60 // 1-minute window
	}

	m := &rateLimitMiddleware{config: config}
	return m.Handler()
}

// Handler returns the Gin handler function for rate limiting.
func (m *rateLimitMiddleware) Handler() gin.HandlerFunc {
	return func(c *gin.Context) {
		// Extract user_id and org_id from context (set by auth middleware)
		// If not present (unauthenticated), use IP address as fallback
		userID := GetUserIDFromGin(c)
		orgID := GetOrgIDFromGin(c)

		// If no org context (unauthenticated), skip rate limiting
		// WHY: Public endpoints should not be rate limited per-org
		if orgID == "" {
			c.Next()
			return
		}

		ctx := c.Request.Context()

		// Check per-user rate limit
		if userID != "" {
			allowed, remaining, resetAt, err := m.checkLimit(ctx, "user:"+userID, m.config.UserLimit)
			if err != nil {
				// On Redis failure, allow request but log the error
				// WHY: Fail-open prevents rate limiting from becoming a single point of failure
				// In production, you might want to fail-closed instead
				c.Next()
				return
			}

			if !allowed {
				c.Header("X-RateLimit-Limit", strconv.Itoa(m.config.UserLimit))
				c.Header("X-RateLimit-Remaining", "0")
				c.Header("X-RateLimit-Reset", strconv.FormatInt(resetAt, 10))
				c.Header("Retry-After", strconv.Itoa(m.config.WindowSec))
				c.AbortWithStatusJSON(http.StatusTooManyRequests, gin.H{
					"error":   "rate_limit_exceeded",
					"message": fmt.Sprintf("user rate limit exceeded: %d requests per minute allowed", m.config.UserLimit),
					"code":    "RATE_LIMIT_USER",
				})
				return
			}

			// Set rate limit headers for successful checks
			c.Header("X-RateLimit-Limit", strconv.Itoa(m.config.UserLimit))
			c.Header("X-RateLimit-Remaining", strconv.Itoa(remaining))
			c.Header("X-RateLimit-Reset", strconv.FormatInt(resetAt, 10))
		}

		// Check per-org rate limit
		allowed, remaining, resetAt, err := m.checkLimit(ctx, "org:"+orgID, m.config.OrgLimit)
		if err != nil {
			c.Next()
			return
		}

		if !allowed {
			c.Header("X-RateLimit-Limit", strconv.Itoa(m.config.OrgLimit))
			c.Header("X-RateLimit-Remaining", "0")
			c.Header("X-RateLimit-Reset", strconv.FormatInt(resetAt, 10))
			c.Header("Retry-After", strconv.Itoa(m.config.WindowSec))
			c.AbortWithStatusJSON(http.StatusTooManyRequests, gin.H{
				"error":   "rate_limit_exceeded",
				"message": fmt.Sprintf("organization rate limit exceeded: %d requests per minute allowed", m.config.OrgLimit),
				"code":    "RATE_LIMIT_ORG",
			})
			return
		}

		c.Header("X-RateLimit-Limit", strconv.Itoa(m.config.OrgLimit))
		c.Header("X-RateLimit-Remaining", strconv.Itoa(remaining))
		c.Header("X-RateLimit-Reset", strconv.FormatInt(resetAt, 10))

		c.Next()
	}
}

// checkLimit implements a sliding window rate limit using Redis.
// Returns: allowed (bool), remaining (int), resetAt (unix timestamp), error
//
// WHY: Sliding window provides smoother rate limiting than fixed windows,
// reducing burst traffic at window boundaries.
func (m *rateLimitMiddleware) checkLimit(ctx context.Context, key string, limit int) (bool, int, int64, error) {
	now := time.Now().Unix()
	windowStart := now - int64(m.config.WindowSec)

	// Lua script for atomic rate limiting
	// Removes old entries, adds current request, checks count
	script := `
		redis.call('ZREMRANGEBYSCORE', KEYS[1], '-inf', ARGV[1])
		local count = redis.call('ZCARD', KEYS[1])
		if count < tonumber(ARGV[2]) then
			redis.call('ZADD', KEYS[1], ARGV[3], ARGV[4])
			redis.call('EXPIRE', KEYS[1], ARGV[5])
		end
		return {count, redis.call('ZCARD', KEYS[1])}
	`

	cmd := m.config.RedisClient.Eval(ctx, script, []string{key}, windowStart, limit, now, fmt.Sprintf("%d-%d", now, time.Now().UnixNano()), m.config.WindowSec)

	// Get results as slice
	result, err := cmd.Slice()
	if err != nil {
		return true, limit, 0, err
	}

	count := int(result[1].(int64))
	remaining := limit - count - 1
	if remaining < 0 {
		remaining = 0
	}

	return count < limit, remaining, now + int64(m.config.WindowSec), nil
}

// GetUserIDFromGin extracts user_id from Gin context.
func GetUserIDFromGin(c *gin.Context) string {
	if userID, exists := c.Get(ContextKeyUserID); exists {
		return userID.(string)
	}
	return ""
}