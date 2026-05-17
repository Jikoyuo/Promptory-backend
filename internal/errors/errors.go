package errors

import (
	"errors"
	"fmt"
)

var (
	ErrNotFound          = errors.New("entity not found")
	ErrUnauthorized      = errors.New("unauthorized")
	ErrForbidden         = errors.New("forbidden")
	ErrConflict          = errors.New("resource conflict")
	ErrBadRequest        = errors.New("bad request")
	ErrInternal          = errors.New("internal server error")
	ErrPaymentRequired   = errors.New("payment required")
	ErrServiceUnavailable = errors.New("service unavailable")
	ErrDuplicateEntry    = errors.New("duplicate entry")
)

type DomainError struct {
	Code    string `json:"code"`
	Message string `json:"message"`
	Field   string `json:"field,omitempty"`
}

func (e *DomainError) Error() string {
	return fmt.Sprintf("%s: %s", e.Code, e.Message)
}

func NewDomainError(code, message string) *DomainError {
	return &DomainError{Code: code, Message: message}
}

func NewValidationError(field, message string) *DomainError {
	return &DomainError{Code: "VALIDATION_ERROR", Message: message, Field: field}
}

func NewNotFoundError(resource string) *DomainError {
	return &DomainError{Code: "NOT_FOUND", Message: fmt.Sprintf("%s not found", resource)}
}

func NewConflictError(resource string, details string) *DomainError {
	return &DomainError{Code: "CONFLICT", Message: fmt.Sprintf("%s conflict: %s", resource, details)}
}

func NewLimitExceededError(limit string) *DomainError {
	return &DomainError{Code: "LIMIT_EXCEEDED", Message: fmt.Sprintf("subscription limit exceeded: %s", limit)}
}