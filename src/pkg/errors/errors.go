// Package errors provides a structured error hierarchy for all services.
// [traces-to: SDK]
package errors

import (
	"errors"
	"fmt"
	"net/http"
)

// AppError is the standard error type for all services.
type AppError struct {
	Code       string `json:"code"`
	Message    string `json:"message"`
	HTTPStatus int    `json:"-"`
	Cause      error  `json:"-"`
}

// Error implements the error interface.
func (e *AppError) Error() string {
	if e.Cause != nil {
		return fmt.Sprintf("%s: %s: %v", e.Code, e.Message, e.Cause)
	}
	return fmt.Sprintf("%s: %s", e.Code, e.Message)
}

// Unwrap returns the underlying cause for errors.Is/As compatibility.
func (e *AppError) Unwrap() error {
	return e.Cause
}

// Sentinel errors matching NATS response envelope codes.
var (
	ErrNotFound          = &AppError{Code: "NOT_FOUND", Message: "resource not found", HTTPStatus: http.StatusNotFound}
	ErrValidation        = &AppError{Code: "VALIDATION_ERROR", Message: "validation failed", HTTPStatus: http.StatusBadRequest}
	ErrInvalidTransition = &AppError{Code: "INVALID_TRANSITION", Message: "invalid state transition", HTTPStatus: http.StatusConflict}
	ErrUnauthorized      = &AppError{Code: "UNAUTHORIZED", Message: "authentication required", HTTPStatus: http.StatusUnauthorized}
	ErrForbidden         = &AppError{Code: "FORBIDDEN", Message: "access denied", HTTPStatus: http.StatusForbidden}
	ErrConflict          = &AppError{Code: "CONFLICT", Message: "resource conflict", HTTPStatus: http.StatusConflict}
	ErrInternal          = &AppError{Code: "INTERNAL_ERROR", Message: "internal server error", HTTPStatus: http.StatusInternalServerError}
	ErrNotImplemented    = &AppError{Code: "NOT_IMPLEMENTED", Message: "not implemented", HTTPStatus: http.StatusNotImplemented}
	ErrTimeout           = &AppError{Code: "TIMEOUT", Message: "request timed out", HTTPStatus: http.StatusGatewayTimeout}
)

// NewNotFound creates a not-found error for a specific entity and ID.
func NewNotFound(entity, id string) *AppError {
	return &AppError{
		Code:       ErrNotFound.Code,
		Message:    fmt.Sprintf("%s with id '%s' not found", entity, id),
		HTTPStatus: ErrNotFound.HTTPStatus,
	}
}

// NewValidation creates a validation error for a specific field and reason.
func NewValidation(field, reason string) *AppError {
	return &AppError{
		Code:       ErrValidation.Code,
		Message:    fmt.Sprintf("validation failed for field '%s': %s", field, reason),
		HTTPStatus: ErrValidation.HTTPStatus,
	}
}

// Wrap wraps an existing error with an application error code and message.
func Wrap(err error, code, message string) *AppError {
	return &AppError{
		Code:       code,
		Message:    message,
		HTTPStatus: http.StatusInternalServerError,
		Cause:      err,
	}
}

// WrapInternal wraps an error as an internal server error.
func WrapInternal(err error, message string) *AppError {
	return &AppError{
		Code:       ErrInternal.Code,
		Message:    message,
		HTTPStatus: ErrInternal.HTTPStatus,
		Cause:      err,
	}
}

// Is checks if an AppError matches a sentinel error by code.
func Is(err error, target *AppError) bool {
	var appErr *AppError
	if errors.As(err, &appErr) {
		return appErr.Code == target.Code
	}
	return false
}

// AsAppError extracts an AppError from an error chain.
func AsAppError(err error) (*AppError, bool) {
	var appErr *AppError
	if errors.As(err, &appErr) {
		return appErr, true
	}
	return nil, false
}
