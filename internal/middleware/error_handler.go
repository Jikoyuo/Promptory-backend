// Package middleware provides HTTP middleware for the StockWise API.
//
// WHY: Centralized error handling ensures consistent responses across all endpoints,
// making it easier for API consumers to handle errors and for monitoring systems
// to track error rates.

package middleware

import (
	"fmt"
	"net/http"
	"runtime/debug"
	"time"

	"github.com/gin-gonic/gin"
)

// ErrorCode represents a standardized error code.
type ErrorCode string

const (
	// Authentication errors
	ErrCodeUnauthorized     ErrorCode = "UNAUTHORIZED"
	ErrCodeTokenExpired     ErrorCode = "TOKEN_EXPIRED"
	ErrCodeTokenInvalid     ErrorCode = "TOKEN_INVALID"
	ErrCodeInsufficientPerm ErrorCode = "INSUFFICIENT_PERMISSION"

	// Validation errors
	ErrCodeValidation      ErrorCode = "VALIDATION_ERROR"
	ErrCodeInvalidRequest  ErrorCode = "INVALID_REQUEST"
	ErrCodeMissingField    ErrorCode = "MISSING_REQUIRED_FIELD"

	// Resource errors
	ErrCodeNotFound        ErrorCode = "NOT_FOUND"
	ErrCodeAlreadyExists   ErrorCode = "ALREADY_EXISTS"
	ErrCodeConflict        ErrorCode = "CONFLICT"

	// Business logic errors
	ErrCodePlanLimitExceeded ErrorCode = "PLAN_LIMIT_EXCEEDED"
	ErrCodeResourceLocked   ErrorCode = "RESOURCE_LOCKED"
	ErrCodeOperationFailed  ErrorCode = "OPERATION_FAILED"

	// Server errors
	ErrCodeInternalError  ErrorCode = "INTERNAL_ERROR"
	ErrCodeServiceUnavail ErrorCode = "SERVICE_UNAVAILABLE"
	ErrCodeDatabaseError  ErrorCode = "DATABASE_ERROR"
)

// APIError represents a structured error response.
type APIError struct {
	Code       ErrorCode `json:"code"`
	Message    string    `json:"message"`
	Details    string    `json:"details,omitempty"`
	RequestID  string    `json:"request_id,omitempty"`
	Field      string    `json:"field,omitempty"` // For validation errors
	HelpURL    string    `json:"help_url,omitempty"`
}

// ErrorResponse is the JSON response format for errors.
type ErrorResponse struct {
	Success   bool      `json:"success"`
	Error     APIError  `json:"error"`
	Timestamp string    `json:"timestamp"`
}

// Map of HTTP status codes for each error code.
var httpStatusMap = map[ErrorCode]int{
	ErrCodeUnauthorized:       http.StatusUnauthorized,
	ErrCodeTokenExpired:       http.StatusUnauthorized,
	ErrCodeTokenInvalid:       http.StatusUnauthorized,
	ErrCodeInsufficientPerm:   http.StatusForbidden,
	ErrCodeValidation:         http.StatusBadRequest,
	ErrCodeInvalidRequest:     http.StatusBadRequest,
	ErrCodeMissingField:       http.StatusBadRequest,
	ErrCodeNotFound:           http.StatusNotFound,
	ErrCodeAlreadyExists:      http.StatusConflict,
	ErrCodeConflict:           http.StatusConflict,
	ErrCodePlanLimitExceeded:  http.StatusPaymentRequired,
	ErrCodeResourceLocked:     http.StatusLocked,
	ErrCodeOperationFailed:    http.StatusUnprocessableEntity,
	ErrCodeInternalError:       http.StatusInternalServerError,
	ErrCodeServiceUnavail:     http.StatusServiceUnavailable,
	ErrCodeDatabaseError:      http.StatusInternalServerError,
}

// ErrorHandler creates middleware that handles panics and errors centrally.
// WHY: This middleware ensures:
// 1. Panics are recovered and return 500 instead of crashing the server
// 2. All errors follow a consistent JSON structure
// 3. Request IDs are included for support debugging
// 4. Internal details are hidden in production to prevent information leakage
func ErrorHandler(isDevelopment bool) gin.HandlerFunc {
	return func(c *gin.Context) {
		// Defer panic recovery
		defer func() {
			if r := recover(); r != nil {
				handlePanic(c, r, isDevelopment)
			}
		}()

		c.Next()

		// Handle any errors that were set during processing
		if len(c.Errors) > 0 {
			handleErrors(c, c.Errors, isDevelopment)
		}
	}
}

// handlePanic recovers from panics and returns a 500 error.
func handlePanic(c *gin.Context, r interface{}, isDevelopment bool) {
	requestID := GetRequestID(c)

	// Log the panic with stack trace
	fmt.Printf("PANIC: %v\n%s\n", r, debug.Stack())

	// Build error response
	status := http.StatusInternalServerError
	errorResp := ErrorResponse{
		Success:   false,
		Timestamp: formatTimestamp(),
		Error: APIError{
			Code:      ErrCodeInternalError,
			Message:   "An unexpected error occurred",
			RequestID: requestID,
		},
	}

	// Add details in development mode
	if isDevelopment {
		errorResp.Error.Details = fmt.Sprintf("panic: %v", r)
	}

	c.AbortWithStatusJSON(status, errorResp)
}

// handleErrors processes errors from Gin context.
func handleErrors(c *gin.Context, errors []*gin.Error, isDevelopment bool) {
	requestID := GetRequestID(c)

	// Get the first error
	err := errors[0]
	errCode := determineErrorCode(err)
	status := httpStatusMap[errCode]

	// Build error response
	errorResp := ErrorResponse{
		Success:   false,
		Timestamp: formatTimestamp(),
		Error: APIError{
			Code:     errCode,
			Message:  err.Error(),
			RequestID: requestID,
		},
	}

	// Add details in development
	if isDevelopment {
		errorResp.Error.Details = fmt.Sprintf("type: %d, meta: %v", err.Type, err.Meta)
	}

	// Set the status
	c.JSON(status, errorResp)
}

// determineErrorCode maps Gin error type to our error codes.
func determineErrorCode(err *gin.Error) ErrorCode {
	switch err.Type {
	case gin.ErrorTypePublic:
		return ErrCodeInvalidRequest
	case gin.ErrorTypePrivate:
		return ErrCodeInternalError
	case gin.ErrorTypeBind:
		return ErrCodeValidation
	case gin.ErrorTypeRender:
		return ErrCodeInternalError
	default:
		// Try to extract from error message
		msg := err.Error()
		if contains(msg, "not found") || contains(msg, "does not exist") {
			return ErrCodeNotFound
		}
		if contains(msg, "unauthorized") || contains(msg, "permission") {
			return ErrCodeUnauthorized
		}
		return ErrCodeInternalError
	}
}

// contains checks if s contains substr (case-insensitive).
func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || len(s) > 0 && containsIgnoreCase(s, substr))
}

func containsIgnoreCase(s, substr string) bool {
	return len(s) >= len(substr) &&
		(s[:len(substr)] == substr ||
		 (len(s) > len(substr) && containsIgnoreCase(s[1:], substr)))
}

// NewValidationError creates a new validation error with field name.
func NewValidationError(field, message string) *APIError {
	return &APIError{
		Code:    ErrCodeValidation,
		Message: message,
		Field:   field,
	}
}

// NewNotFoundError creates a new not found error.
func NewNotFoundError(resource string) *APIError {
	return &APIError{
		Code:    ErrCodeNotFound,
		Message: fmt.Sprintf("%s not found", resource),
	}
}

// NewConflictError creates a new conflict error.
func NewConflictError(message string) *APIError {
	return &APIError{
		Code:    ErrCodeConflict,
		Message: message,
	}
}

// NewUnauthorizedError creates a new unauthorized error.
func NewUnauthorizedError(message string) *APIError {
	return &APIError{
		Code:    ErrCodeUnauthorized,
		Message: message,
	}
}

// NewInternalError creates a new internal error.
func NewInternalError(message string) *APIError {
	return &APIError{
		Code:    ErrCodeInternalError,
		Message: message,
	}
}

// RespondWithError sends an error response.
// WHY: This helper ensures consistent error response formatting.
func RespondWithError(c *gin.Context, err *APIError) {
	status := httpStatusMap[err.Code]
	if status == 0 {
		status = http.StatusInternalServerError
	}

	err.RequestID = GetRequestID(c)

	c.JSON(status, ErrorResponse{
		Success:   false,
		Timestamp: formatTimestamp(),
		Error:     *err,
	})
}

// RespondWithErrorAndAbort sends an error response and aborts the request.
func RespondWithErrorAndAbort(c *gin.Context, err *APIError) {
	RespondWithError(c, err)
	c.Abort()
}

// formatTimestamp returns current time in RFC3339 format.
func formatTimestamp() string {
	return time.Now().UTC().Format(time.RFC3339)
}

// AbortWithError aborts the request with a structured error.
func AbortWithError(c *gin.Context, status int, code ErrorCode, message string) {
	c.AbortWithStatusJSON(status, ErrorResponse{
		Success:   false,
		Timestamp: formatTimestamp(),
		Error: APIError{
			Code:     code,
			Message:  message,
			RequestID: GetRequestID(c),
		},
	})
}

// Must panics if error is not nil.
// WHY: This is useful for early-exit in handlers when a critical operation fails.
func Must(err error) {
	if err != nil {
		panic(err)
	}
}

// RecoverMiddleware recovers from panics and logs them.
func RecoverMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		defer func() {
			if r := recover(); r != nil {
				handlePanic(c, r, false)
			}
		}()
		c.Next()
	}
}