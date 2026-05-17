package repository

import (
	"errors"
	"fmt"

	"gorm.io/gorm"
)

// Repository error types.
var (
	// ErrNotFound indicates the requested resource was not found.
	ErrNotFound = errors.New("resource not found")

	// ErrConflict indicates a conflict with existing data (e.g., duplicate SKU).
	ErrConflict = errors.New("resource conflict")

	// ErrForbidden indicates the user lacks permission.
	ErrForbidden = errors.New("forbidden")

	// ErrLimitExceeded indicates a subscription plan limit was exceeded.
	ErrLimitExceeded = errors.New("subscription limit exceeded")

	// ErrInvalidInput indicates invalid input parameters.
	ErrInvalidInput = errors.New("invalid input")

	// ErrTransactionFailed indicates a database transaction failed.
	ErrTransactionFailed = errors.New("transaction failed")
)

// RepositoryError wraps repository errors with additional context.
type RepositoryError struct {
	Op  string
	Err error
}

func (e *RepositoryError) Error() string {
	return fmt.Sprintf("repository.%s: %v", e.Op, e.Err)
}

func (e *RepositoryError) Unwrap() error {
	return e.Err
}

// NewRepositoryError creates a new repository error with operation context.
func NewRepositoryError(op string, err error) *RepositoryError {
	return &RepositoryError{Op: op, Err: err}
}

// IsNotFound checks if err is an ErrNotFound.
func IsNotFound(err error) bool {
	return errors.Is(err, ErrNotFound)
}

// IsConflict checks if err is an ErrConflict.
func IsConflict(err error) bool {
	return errors.Is(err, ErrConflict)
}

// IsLimitExceeded checks if err is an ErrLimitExceeded.
func IsLimitExceeded(err error) bool {
	return errors.Is(err, ErrLimitExceeded)
}

// IsGormNotFound checks if a GORM error is a "record not found" error.
func IsGormNotFound(err error) bool {
	return errors.Is(err, gorm.ErrRecordNotFound)
}

// AsRepositoryError attempts to extract a RepositoryError from an error chain.
func AsRepositoryError(err error) (*RepositoryError, bool) {
	var repoErr *RepositoryError
	if errors.As(err, &repoErr) {
		return repoErr, true
	}
	return nil, false
}