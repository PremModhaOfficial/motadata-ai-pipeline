// Package errors provides the application error hierarchy for the platform.
// All application errors use AppError as the base type with error codes
// that map to HTTP status codes at the API boundary.
// [traces-to: ALL]
package errors

import "fmt"

// FieldError represents a single field validation error.
type FieldError struct {
	Field   string `msgpack:"field"`
	Message string `msgpack:"message"`
}

// AppError is the base application error type used across all services.
type AppError struct {
	Code    string       `msgpack:"code"`
	Message string       `msgpack:"message"`
	Details []FieldError `msgpack:"details"`
	Cause   error        `msgpack:"-"`
}

// Error implements the error interface.
func (e *AppError) Error() string {
	if e.Cause != nil {
		return fmt.Sprintf("%s: %s: %v", e.Code, e.Message, e.Cause)
	}
	return fmt.Sprintf("%s: %s", e.Code, e.Message)
}

// Unwrap returns the underlying error for errors.Is/As compatibility.
func (e *AppError) Unwrap() error {
	return e.Cause
}

// Is reports whether any error in the chain matches target by code.
func (e *AppError) Is(target error) bool {
	t, ok := target.(*AppError)
	if !ok {
		return false
	}
	return e.Code == t.Code
}

// WithCause returns a copy of the AppError with the given underlying cause.
func (e *AppError) WithCause(err error) *AppError {
	return &AppError{
		Code:    e.Code,
		Message: e.Message,
		Details: e.Details,
		Cause:   err,
	}
}

// WithMessage returns a copy of the AppError with the given message.
func (e *AppError) WithMessage(msg string) *AppError {
	return &AppError{
		Code:    e.Code,
		Message: msg,
		Details: e.Details,
		Cause:   e.Cause,
	}
}

// Sentinel errors shared across all services.
var (
	ErrNotFound          = &AppError{Code: "NOT_FOUND", Message: "resource not found"}
	ErrConflict          = &AppError{Code: "CONFLICT", Message: "resource conflict"}
	ErrValidation        = &AppError{Code: "VALIDATION_ERROR", Message: "validation failed"}
	ErrUnauthorized      = &AppError{Code: "UNAUTHORIZED", Message: "authentication required"}
	ErrForbidden         = &AppError{Code: "FORBIDDEN", Message: "insufficient permissions"}
	ErrInternal          = &AppError{Code: "INTERNAL_ERROR", Message: "internal server error"}
	ErrNotImplemented    = &AppError{Code: "NOT_IMPLEMENTED", Message: "not implemented"}
	ErrVersionConflict   = &AppError{Code: "VERSION_CONFLICT", Message: "optimistic locking conflict"}
	ErrTenantNotFound    = &AppError{Code: "TENANT_NOT_FOUND", Message: "tenant not found"}
	ErrDeactivated       = &AppError{Code: "DEACTIVATED", Message: "resource is deactivated"}
	ErrInvalidTransition = &AppError{Code: "INVALID_TRANSITION", Message: "invalid state transition"}
	ErrTimeout           = &AppError{Code: "TIMEOUT", Message: "request timed out"}
	ErrBadRequest        = &AppError{Code: "BAD_REQUEST", Message: "bad request"}
)

// New creates a new AppError with the given code and message.
func New(code, message string) *AppError {
	return &AppError{Code: code, Message: message}
}

// Wrap wraps an error with an AppError code and message.
func Wrap(err error, code, message string) *AppError {
	return &AppError{
		Code:    code,
		Message: message,
		Cause:   err,
	}
}

// NewValidationError creates a validation error with field details.
func NewValidationError(details ...FieldError) *AppError {
	return &AppError{
		Code:    ErrValidation.Code,
		Message: ErrValidation.Message,
		Details: details,
	}
}

// HTTPStatus maps an AppError code to an HTTP status code.
func HTTPStatus(err *AppError) int {
	switch err.Code {
	case ErrNotFound.Code, ErrTenantNotFound.Code:
		return 404
	case ErrConflict.Code, ErrVersionConflict.Code:
		return 409
	case ErrValidation.Code, ErrBadRequest.Code:
		return 400
	case ErrUnauthorized.Code:
		return 401
	case ErrForbidden.Code:
		return 403
	case ErrDeactivated.Code:
		return 403
	case ErrInvalidTransition.Code:
		return 422
	case ErrNotImplemented.Code:
		return 501
	case ErrTimeout.Code:
		return 504
	default:
		return 500
	}
}
