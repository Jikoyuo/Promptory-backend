// Package middleware provides HTTP middleware for the StockWise API.
//
// WHY: Request IDs enable distributed tracing, log correlation, and debugging.
// Every request should have a unique ID that travels through the entire call stack.

package middleware

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"time"

	"github.com/gin-gonic/gin"
)

// RequestIDHeader is the HTTP header name for request ID.
const RequestIDHeader = "X-Request-ID"

// ResponseIDHeader is the alternative header name some clients use.
const ResponseIDHeader = "X-Correlation-ID"

// contextKeyRequestID struct{}
// WHY: Using a struct as context key prevents collisions with other packages.
type contextKeyRequestID struct{}

// RequestID middleware generates a unique ID for each request.
// The ID is:
// - Added to the Gin context for handlers to access
// - Set in response headers for client correlation
// - Propagated to derived contexts for downstream services
//
// WHY: A unique request ID is essential for:
// 1. Log correlation - linking all logs from a single request
// 2. Debugging - tracing a request through multiple services
// 3. Support - giving users a reference ID when reporting issues
func RequestID() gin.HandlerFunc {
	return func(c *gin.Context) {
		// Check if client already provided a request ID (propagation from upstream)
		requestID := c.GetHeader(RequestIDHeader)
		if requestID == "" {
			requestID = c.GetHeader(ResponseIDHeader)
		}

		// Generate a new ID if not provided
		if requestID == "" {
			requestID = generateRequestID()
		}

		// Store in Gin context for handlers
		c.Set("request_id", requestID)

		// Also store in request context for propagation to other services
		ctx := contextWithRequestID(c.Request.Context(), requestID)
		c.Request = c.Request.WithContext(ctx)

		// Set in response headers
		c.Header(RequestIDHeader, requestID)
		c.Header(ResponseIDHeader, requestID)

		c.Next()
	}
}

// generateRequestID creates a new unique request ID.
// Format: <timestamp>-<random>
// WHY: Hybrid format combines time-based ordering with random uniqueness.
// Timestamp makes IDs human-readable and sortable; random ensures uniqueness.
func generateRequestID() string {
	// Use crypto/rand for cryptographically secure random bytes
	bytes := make([]byte, 8)
	if _, err := rand.Read(bytes); err != nil {
		// Fallback to less secure random if crypto fails (should not happen)
		bytes = []byte{1, 2, 3, 4, 5, 6, 7, 8}
	}
	ts := time.Now().Unix()
	return fmt.Sprintf("%d-%s", ts, hex.EncodeToString(bytes))
}

// contextWithRequestID stores the request ID in the context.
func contextWithRequestID(ctx context.Context, requestID string) context.Context {
	return context.WithValue(ctx, contextKeyRequestID{}, requestID)
}

// GetRequestID extracts the request ID from Gin context.
// Returns empty string if not present.
func GetRequestID(c *gin.Context) string {
	if id, exists := c.Get("request_id"); exists {
		if str, ok := id.(string); ok {
			return str
		}
	}
	return ""
}

// GetRequestIDFromContext extracts the request ID from the standard context.
func GetRequestIDFromContext(ctx context.Context) string {
	if id, ok := ctx.Value(contextKeyRequestID{}).(string); ok {
		return id
	}
	return ""
}

// RequestIDWithValue is a helper to get request ID as a string.
// Returns "unknown" if no ID is present.
func RequestIDWithValue(ctx context.Context) string {
	if id := GetRequestIDFromContext(ctx); id != "" {
		return id
	}
	return "unknown"
}