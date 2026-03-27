// Package errors provides the standard application error type and sentinel errors
// for all incident management services.
// [traces-to: sdk]
package errors

import (
	"errors"
	"fmt"
)

// AppError is the standard error type for all services. It carries a machine-readable
// code, human-readable message, HTTP-equivalent status, and optional structured details.
type AppError struct {
	Code    string         `json:"code"`
	Message string         `json:"message"`
	Status  int            `json:"status"`
	Details map[string]any `json:"details,omitempty"`
	Err     error          `json:"-"`
}

// Error implements the error interface.
func (e *AppError) Error() string {
	if e.Err != nil {
		return fmt.Sprintf("%s: %s: %v", e.Code, e.Message, e.Err)
	}
	return fmt.Sprintf("%s: %s", e.Code, e.Message)
}

// Unwrap returns the underlying error for errors.Is/As chain traversal.
func (e *AppError) Unwrap() error {
	return e.Err
}

// Sentinel errors used across all services.
var (
	ErrNotFound        = &AppError{Code: "NOT_FOUND", Message: "resource not found", Status: 404}
	ErrValidation      = &AppError{Code: "VALIDATION_FAILED", Message: "validation failed", Status: 400}
	ErrUnauthorized    = &AppError{Code: "UNAUTHORIZED", Message: "unauthorized", Status: 401}
	ErrForbidden       = &AppError{Code: "FORBIDDEN", Message: "forbidden", Status: 403}
	ErrConflict        = &AppError{Code: "CONFLICT", Message: "conflict", Status: 409}
	ErrVersionMismatch = &AppError{Code: "VERSION_MISMATCH", Message: "version mismatch", Status: 409}
	ErrInternal        = &AppError{Code: "INTERNAL_ERROR", Message: "internal error", Status: 500}
	ErrTimeout         = &AppError{Code: "TIMEOUT", Message: "request timed out", Status: 504}
)

// Wrap creates a new AppError wrapping an existing error with context.
// The returned AppError inherits the status from the sentinel if err is an AppError,
// otherwise defaults to 500.
func Wrap(err error, code string, message string) *AppError {
	status := 500
	var appErr *AppError
	if errors.As(err, &appErr) {
		status = appErr.Status
	}
	return &AppError{
		Code:    code,
		Message: message,
		Status:  status,
		Err:     err,
	}
}

// WrapWithDetails creates a new AppError with additional structured details.
func WrapWithDetails(err error, code string, message string, details map[string]any) *AppError {
	appErr := Wrap(err, code, message)
	appErr.Details = details
	return appErr
}

// New creates a new AppError without wrapping an existing error.
func New(code string, message string, status int) *AppError {
	return &AppError{
		Code:    code,
		Message: message,
		Status:  status,
	}
}

// Is checks if an error chain contains a specific AppError code.
// It traverses the full error chain and matches by Code field.
func Is(err error, target *AppError) bool {
	for err != nil {
		var appErr *AppError
		if errors.As(err, &appErr) {
			if appErr.Code == target.Code {
				return true
			}
			err = appErr.Err
		} else {
			break
		}
	}
	return false
}

// From converts any error to an AppError. If the error is already an AppError,
// it is returned as-is. Otherwise, it wraps it as an internal error.
func From(err error) *AppError {
	if err == nil {
		return nil
	}
	var appErr *AppError
	if errors.As(err, &appErr) {
		return appErr
	}
	return &AppError{
		Code:    ErrInternal.Code,
		Message: err.Error(),
		Status:  ErrInternal.Status,
		Err:     err,
	}
}
