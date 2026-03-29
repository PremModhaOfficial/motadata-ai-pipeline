// [traces-to: ALL]
package errors

import (
	"errors"
	"fmt"
	"testing"
)

func TestAppError_Error(t *testing.T) {
	tests := []struct {
		name     string
		err      *AppError
		expected string
	}{
		{
			name:     "without cause",
			err:      &AppError{Code: "NOT_FOUND", Message: "user not found"},
			expected: "NOT_FOUND: user not found",
		},
		{
			name:     "with cause",
			err:      &AppError{Code: "INTERNAL_ERROR", Message: "db failed", Cause: fmt.Errorf("conn refused")},
			expected: "INTERNAL_ERROR: db failed: conn refused",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.err.Error(); got != tt.expected {
				t.Errorf("Error() = %q, want %q", got, tt.expected)
			}
		})
	}
}

func TestAppError_Unwrap(t *testing.T) {
	cause := fmt.Errorf("root cause")
	err := &AppError{Code: "TEST", Message: "test", Cause: cause}
	if err.Unwrap() != cause {
		t.Error("Unwrap() did not return the cause")
	}
	nilCause := &AppError{Code: "TEST", Message: "test"}
	if nilCause.Unwrap() != nil {
		t.Error("Unwrap() should return nil when no cause")
	}
}

func TestAppError_Is(t *testing.T) {
	tests := []struct {
		name   string
		err    *AppError
		target error
		want   bool
	}{
		{
			name:   "same code matches",
			err:    &AppError{Code: "NOT_FOUND", Message: "a"},
			target: ErrNotFound,
			want:   true,
		},
		{
			name:   "different code does not match",
			err:    &AppError{Code: "CONFLICT", Message: "a"},
			target: ErrNotFound,
			want:   false,
		},
		{
			name:   "non-AppError target returns false",
			err:    &AppError{Code: "NOT_FOUND", Message: "a"},
			target: fmt.Errorf("not found"),
			want:   false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.err.Is(tt.target); got != tt.want {
				t.Errorf("Is() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestAppError_WithCause(t *testing.T) {
	original := ErrNotFound
	cause := fmt.Errorf("pg error")
	wrapped := original.WithCause(cause)
	if wrapped.Code != original.Code {
		t.Errorf("code mismatch: got %s, want %s", wrapped.Code, original.Code)
	}
	if !errors.Is(wrapped, original) {
		t.Error("wrapped should match original via Is()")
	}
	if wrapped.Unwrap() != cause {
		t.Error("wrapped should have cause")
	}
	if original.Cause != nil {
		t.Error("original should not be mutated")
	}
}

func TestAppError_WithMessage(t *testing.T) {
	original := ErrNotFound
	custom := original.WithMessage("user not found")
	if custom.Message != "user not found" {
		t.Errorf("message = %q, want %q", custom.Message, "user not found")
	}
	if custom.Code != original.Code {
		t.Errorf("code mismatch")
	}
}

func TestNew(t *testing.T) {
	err := New("CUSTOM", "custom error")
	if err.Code != "CUSTOM" || err.Message != "custom error" {
		t.Errorf("New() = %+v", err)
	}
}

func TestWrap(t *testing.T) {
	cause := fmt.Errorf("root")
	err := Wrap(cause, "WRAP_CODE", "wrapped")
	if err.Code != "WRAP_CODE" || err.Cause != cause {
		t.Errorf("Wrap() = %+v", err)
	}
}

func TestNewValidationError(t *testing.T) {
	ve := NewValidationError(
		FieldError{Field: "email", Message: "required"},
		FieldError{Field: "name", Message: "too short"},
	)
	if ve.Code != "VALIDATION_ERROR" {
		t.Errorf("code = %s, want VALIDATION_ERROR", ve.Code)
	}
	if len(ve.Details) != 2 {
		t.Errorf("details count = %d, want 2", len(ve.Details))
	}
}

func TestHTTPStatus(t *testing.T) {
	tests := []struct {
		err    *AppError
		status int
	}{
		{ErrNotFound, 404},
		{ErrConflict, 409},
		{ErrValidation, 400},
		{ErrUnauthorized, 401},
		{ErrForbidden, 403},
		{ErrInternal, 500},
		{ErrNotImplemented, 501},
		{ErrTimeout, 504},
		{ErrVersionConflict, 409},
		{ErrTenantNotFound, 404},
		{ErrDeactivated, 403},
		{ErrInvalidTransition, 422},
		{ErrBadRequest, 400},
		{New("UNKNOWN", "unknown"), 500},
	}
	for _, tt := range tests {
		t.Run(tt.err.Code, func(t *testing.T) {
			if got := HTTPStatus(tt.err); got != tt.status {
				t.Errorf("HTTPStatus(%s) = %d, want %d", tt.err.Code, got, tt.status)
			}
		})
	}
}
