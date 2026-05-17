// Package middleware provides HTTP middleware for the StockWise API.
//
// WHY: Middleware provides a way to compose cross-cutting concerns like
// authentication, CORS, logging, and rate limiting in a clean, reusable manner
// using the Gin framework's middleware pattern.

package middleware

import (
	"os"
	"strings"

	"github.com/gin-gonic/gin"
)

// allowedOrigins defines which origins are permitted in each environment.
// WHY: Restricting origins prevents cross-site request forgery attacks while
// allowing legitimate frontends to access the API.
var allowedOrigins = map[string][]string{
	"development": {"http://localhost:3000", "http://localhost:8080"},
	"staging":     {"https://staging.stockwise.io", "https://app.staging.stockwise.io"},
	"production":  {"https://stockwise.io", "https://app.stockwise.io"},
}

// CORS provides Cross-Origin Resource Sharing middleware.
//
// WHY: Browsers block cross-origin requests by default (same-origin policy).
// CORS headers tell browsers which origins are allowed to access resources,
// enabling frontend applications on different domains to use the API.
func CORS() gin.HandlerFunc {
	return func(c *gin.Context) {
		origin := c.GetHeader("Origin")
		env := os.Getenv("APP_ENV")

		if origin != "" && isOriginAllowed(origin, env) {
			c.Header("Access-Control-Allow-Origin", origin)
			// WHY: Allow credentials is needed for authentication cookies/tokens
			// to be sent with cross-origin requests
			c.Header("Access-Control-Allow-Credentials", "true")

			// Track origin for Vary header to improve cache efficiency
			c.Header("Vary", "Origin")
		}

		// Preflight requests (OPTIONS) must return immediately with CORS headers
		// without running the main handler chain.
		if c.Request.Method == "OPTIONS" {
			c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")
			c.Header("Access-Control-Allow-Headers", strings.Join([]string{
				"Origin",
				"Content-Type",
				"Accept",
				"Authorization",
				"X-Request-ID",
				"X-Organization-ID",
			}, ", "))
			c.Header("Access-Control-Max-Age", "86400") // 24 hours — reduces preflight overhead

			c.AbortWithStatus(204)
			return
		}

		c.Next()
	}
}

// isOriginAllowed checks if the given origin is permitted for the environment.
// WHY: Unknown/empty APP_ENV must NOT fall back to development origins — that
// would silently allow http://localhost:3000 in production. Default to "deny
// all" and require ALLOWED_ORIGINS to be set explicitly.
func isOriginAllowed(origin, env string) bool {
	if origins, ok := allowedOrigins[env]; ok {
		for _, allowed := range origins {
			if allowed == origin {
				return true
			}
		}
	}

	// ALLOWED_ORIGINS overrides/augments the per-env list. Required for any
	// non-{development,staging,production} environment.
	if extra := os.Getenv("ALLOWED_ORIGINS"); extra != "" {
		for _, allowed := range strings.Split(extra, ",") {
			if strings.TrimSpace(allowed) == origin {
				return true
			}
		}
	}

	return false
}