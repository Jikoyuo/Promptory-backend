// Package middleware provides HTTP middleware for the StockWise API.
//
// WHY: Structured logging provides visibility into API behavior, helps debug
// issues, and enables performance monitoring. JSON logs are machine-parseable
// and work well with log aggregation systems like ELK, Datadog, or CloudWatch.

package middleware

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

// LogLevel represents the severity of a log entry.
type LogLevel int

const (
	LevelDebug LogLevel = iota
	LevelInfo
	LevelWarn
	LevelError
)

func (l LogLevel) String() string {
	switch l {
	case LevelDebug:
		return "DEBUG"
	case LevelInfo:
		return "INFO"
	case LevelWarn:
		return "WARN"
	case LevelError:
		return "ERROR"
	default:
		return "UNKNOWN"
	}
}

// LoggerConfig holds configuration for the logging middleware.
type LoggerConfig struct {
	// Minimum log level to output
	Level LogLevel
	// Output writer (defaults to os.Stdout)
	Writer io.Writer
	// Whether to include request body in logs
	IncludeBody bool
	// Whether to include response body in logs
	IncludeResponseBody bool
	// Keys to exclude from body logging (e.g., passwords, tokens)
	RedactKeys []string
}

// logEntry represents a structured log entry.
type logEntry struct {
	Timestamp string `json:"timestamp"`
	Level     string `json:"level"`
	RequestID string `json:"request_id,omitempty"`
	Method    string `json:"method"`
	Path      string `json:"path"`
	Status    int    `json:"status"`
	Latency   string `json:"latency"`
	ClientIP  string `json:"client_ip"`
	UserID    string `json:"user_id,omitempty"`
	OrgID     string `json:"org_id,omitempty"`
	Error     string `json:"error,omitempty"`
	BodySize  int    `json:"body_size"`
}

// responseWriter wraps gin.ResponseWriter to capture response size.
type responseWriter struct {
	gin.ResponseWriter
	size int
}

func (w *responseWriter) Write(data []byte) (int, error) {
	n, err := w.ResponseWriter.Write(data)
	w.size += n
	return n, err
}

// Logger creates a structured logging middleware.
// WHY: This middleware logs every request with relevant metadata, enabling
// debugging and monitoring. JSON format is chosen for easy parsing by log systems.
func Logger(config LoggerConfig) gin.HandlerFunc {
	// Set defaults
	if config.Writer == nil {
		config.Writer = os.Stdout
	}
	if config.Level == 0 {
		config.Level = LevelInfo
	}

	return func(c *gin.Context) {
		start := time.Now()

		// Generate request ID if not present
		requestID := GetRequestID(c)
		if requestID == "" {
			requestID = c.GetHeader("X-Request-ID")
		}

		// Read request body for logging (if enabled)
		if config.IncludeBody {
			if body, err := io.ReadAll(c.Request.Body); err == nil {
				_ = redact(body, config.RedactKeys)
				// Restore body for handler
				c.Request.Body = io.NopCloser(bytes.NewReader(body))
			}
		}

		// Wrap response writer to capture size
		wrapped := &responseWriter{ResponseWriter: c.Writer, size: 0}
		c.Writer = wrapped

		// Process request
		c.Next()

		// Calculate latency
		latency := time.Since(start)

		// Get response status
		status := c.Writer.Status()

		// Determine log level based on status code
		level := LevelInfo
		if status >= 500 {
			level = LevelError
		} else if status >= 400 {
			level = LevelWarn
		}

		// Skip if below minimum level
		if level < config.Level {
			return
		}

		// Build log entry
		entry := logEntry{
			Timestamp: time.Now().UTC().Format(time.RFC3339),
			Level:     level.String(),
			RequestID: requestID,
			Method:    c.Request.Method,
			Path:      c.Request.URL.Path,
			Status:    status,
			Latency:   latency.String(),
			ClientIP:  c.ClientIP(),
			UserID:    GetUserIDFromGin(c),
			OrgID:     GetOrgIDFromGin(c),
			BodySize:  wrapped.size,
		}

		// Add error if present
		if len(c.Errors) > 0 {
			entry.Error = c.Errors.String()
		}

		// Log as JSON
		logJSON, _ := json.Marshal(entry)
		fmt.Fprintln(config.Writer, string(logJSON))
	}
}

// redact removes sensitive values from body content.
// WHY: Passwords, tokens, and other secrets should not appear in logs.
func redact(body []byte, keys []string) []byte {
	if len(keys) == 0 {
		return body
	}

	var result map[string]interface{}
	if err := json.Unmarshal(body, &result); err != nil {
		return body
	}

	for _, key := range keys {
		if val, ok := result[key]; ok {
			result[key] = "[REDACTED]"
			_ = val // suppress unused warning
		}
	}

	redacted, _ := json.Marshal(result)
	return redacted
}

// LogDebug logs a debug message with structured context.
func LogDebug(c *gin.Context, message string, fields ...func(*logEntry)) {
	logWithLevel(c, LevelDebug, message, fields...)
}

// LogInfo logs an info message with structured context.
func LogInfo(c *gin.Context, message string, fields ...func(*logEntry)) {
	logWithLevel(c, LevelInfo, message, fields...)
}

// LogWarn logs a warning message with structured context.
func LogWarn(c *gin.Context, message string, fields ...func(*logEntry)) {
	logWithLevel(c, LevelWarn, message, fields...)
}

// LogError logs an error message with structured context.
func LogError(c *gin.Context, message string, fields ...func(*logEntry)) {
	logWithLevel(c, LevelError, message, fields...)
}

func logWithLevel(c *gin.Context, level LogLevel, message string, fields ...func(*logEntry)) {
	entry := &logEntry{
		Timestamp: time.Now().UTC().Format(time.RFC3339),
		Level:     level.String(),
		RequestID: GetRequestID(c),
	}

	for _, f := range fields {
		f(entry)
	}

	// Add custom message as error field
	if message != "" {
		entry.Error = message
	}

	logJSON, _ := json.Marshal(entry)
	fmt.Fprintln(os.Stdout, string(logJSON))
}

// Field helpers for structured logging
func WithUserID(userID string) func(*logEntry) {
	return func(e *logEntry) {
		e.UserID = userID
	}
}

func WithOrgID(orgID string) func(*logEntry) {
	return func(e *logEntry) {
		e.OrgID = orgID
	}
}

func WithStatus(status int) func(*logEntry) {
	return func(e *logEntry) {
		e.Status = status
	}
}

func WithPath(path string) func(*logEntry) {
	return func(e *logEntry) {
		e.Path = path
	}
}

func WithLatency(latency string) func(*logEntry) {
	return func(e *logEntry) {
		e.Latency = latency
	}
}

// DefaultLogger creates a logger with sensible defaults for production.
func DefaultLogger() gin.HandlerFunc {
	return Logger(LoggerConfig{
		Level:       LevelInfo,
		IncludeBody: false,
		RedactKeys:  []string{"password", "token", "secret", "api_key", "authorization"},
	})
}

// DevLogger creates a logger optimized for development with more verbosity.
func DevLogger() gin.HandlerFunc {
	return Logger(LoggerConfig{
		Level:        LevelDebug,
		IncludeBody:  true,
		RedactKeys:   []string{"password", "token", "secret", "api_key"},
	})
}

// sanitizePath removes query parameters from path for cleaner logs.
// WHY: Query params can contain sensitive data and create high-cardinality log entries.
func sanitizePath(path string) string {
	if idx := strings.Index(path, "?"); idx != -1 {
		return path[:idx]
	}
	return path
}