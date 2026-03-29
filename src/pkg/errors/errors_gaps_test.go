// Gap-filling unit tests for pkg/errors.
// Covers: errors.Is chain traversal, errors.As, WithMessage preserves Cause,
// NewValidationError with zero fields, Wrap preserves message, AppError nil Cause.
// [traces-to: ALL]
package errors

import (
	"errors"
	"fmt"
	"testing"
)

// TestErrorsIs_ChainTraversal verifies errors.Is works through wrapped errors.
func TestErrorsIs_ChainTraversal(t *testing.T) {
	t.Parallel()
	inner := ErrNotFound
	wrapped := fmt.Errorf("outer: %w", inner)
	if !errors.Is(wrapped, inner) {
		t.Error("errors.Is should find ErrNotFound in wrapped chain")
	}
}

// TestErrorsAs_ExtractsAppError verifies errors.As extracts AppError from wrapped chain.
func TestErrorsAs_ExtractsAppError(t *testing.T) {
	t.Parallel()
	inner := ErrNotFound.WithMessage("user not found")
	wrapped := fmt.Errorf("outer: %w", inner)
	var appErr *AppError
	if !errors.As(wrapped, &appErr) {
		t.Error("errors.As should extract AppError from wrapped error")
	}
	if appErr.Code != ErrNotFound.Code {
		t.Errorf("Code = %q, want %q", appErr.Code, ErrNotFound.Code)
	}
}

// TestWithMessage_PreservesCause verifies WithMessage copies Cause from original.
func TestWithMessage_PreservesCause(t *testing.T) {
	t.Parallel()
	cause := fmt.Errorf("root cause")
	original := ErrInternal.WithCause(cause)
	withMsg := original.WithMessage("custom message")
	if withMsg.Cause != cause {
		t.Error("WithMessage should preserve Cause from original")
	}
	if withMsg.Code != ErrInternal.Code {
		t.Errorf("Code = %q, want %q", withMsg.Code, ErrInternal.Code)
	}
	if withMsg.Message != "custom message" {
		t.Errorf("Message = %q, want custom message", withMsg.Message)
	}
}

// TestWithCause_PreservesDetails verifies WithCause copies Details from original.
func TestWithCause_PreservesDetails(t *testing.T) {
	t.Parallel()
	original := NewValidationError(
		FieldError{Field: "email", Message: "required"},
	)
	cause := fmt.Errorf("db error")
	withCause := original.WithCause(cause)
	if len(withCause.Details) != 1 {
		t.Errorf("Details count = %d, want 1", len(withCause.Details))
	}
	if withCause.Details[0].Field != "email" {
		t.Errorf("Details[0].Field = %q, want email", withCause.Details[0].Field)
	}
}

// TestNewValidationError_ZeroFields creates error with no details.
func TestNewValidationError_ZeroFields_EmptyDetails(t *testing.T) {
	t.Parallel()
	ve := NewValidationError()
	if ve.Code != ErrValidation.Code {
		t.Errorf("Code = %q, want %q", ve.Code, ErrValidation.Code)
	}
	if len(ve.Details) != 0 {
		t.Errorf("Details count = %d, want 0", len(ve.Details))
	}
}

// TestNewValidationError_MultipleFields stores all field errors.
func TestNewValidationError_MultipleFields_AllStored(t *testing.T) {
	t.Parallel()
	ve := NewValidationError(
		FieldError{Field: "name", Message: "required"},
		FieldError{Field: "email", Message: "invalid format"},
		FieldError{Field: "phone", Message: "too short"},
	)
	if len(ve.Details) != 3 {
		t.Errorf("Details count = %d, want 3", len(ve.Details))
	}
}

// TestWrap_ErrorString verifies the error string includes code, message, and cause.
func TestWrap_ErrorString_IncludesAllParts(t *testing.T) {
	t.Parallel()
	cause := fmt.Errorf("connection refused")
	err := Wrap(cause, "DB_ERROR", "database unavailable")
	s := err.Error()
	if s != "DB_ERROR: database unavailable: connection refused" {
		t.Errorf("Error() = %q", s)
	}
}

// TestAppError_Is_SameInstance matches itself.
func TestAppError_Is_SameInstance(t *testing.T) {
	t.Parallel()
	err := &AppError{Code: "NOT_FOUND", Message: "item"}
	if !err.Is(err) {
		t.Error("AppError.Is should match itself")
	}
}

// TestHTTPStatus_AllSentinels maps every sentinel to expected status.
func TestHTTPStatus_AllSentinels_Complete(t *testing.T) {
	t.Parallel()
	tests := []struct {
		err    *AppError
		status int
	}{
		{ErrNotFound, 404},
		{ErrTenantNotFound, 404},
		{ErrConflict, 409},
		{ErrVersionConflict, 409},
		{ErrValidation, 400},
		{ErrBadRequest, 400},
		{ErrUnauthorized, 401},
		{ErrForbidden, 403},
		{ErrDeactivated, 403},
		{ErrInternal, 500},
		{ErrNotImplemented, 501},
		{ErrTimeout, 504},
		{ErrInvalidTransition, 422},
	}
	for _, tt := range tests {
		t.Run(tt.err.Code, func(t *testing.T) {
			t.Parallel()
			got := HTTPStatus(tt.err)
			if got != tt.status {
				t.Errorf("HTTPStatus(%s) = %d, want %d", tt.err.Code, got, tt.status)
			}
		})
	}
}

// TestHTTPStatus_UnknownCode returns 500.
func TestHTTPStatus_UnknownCode_Returns500(t *testing.T) {
	t.Parallel()
	err := New("CUSTOM_UNKNOWN_CODE", "something happened")
	got := HTTPStatus(err)
	if got != 500 {
		t.Errorf("HTTPStatus(unknown) = %d, want 500", got)
	}
}

// TestNew_EmptyCodeAndMessage does not panic.
func TestNew_EmptyCodeAndMessage_NoPanic(t *testing.T) {
	t.Parallel()
	err := New("", "")
	if err == nil {
		t.Error("New() returned nil")
	}
	if err.Code != "" || err.Message != "" {
		t.Errorf("unexpected values: %+v", err)
	}
}

// TestAppError_Error_NilCause only shows code and message.
func TestAppError_Error_NilCause_NoCauseInString(t *testing.T) {
	t.Parallel()
	err := &AppError{Code: "TEST", Message: "test message"}
	s := err.Error()
	if s != "TEST: test message" {
		t.Errorf("Error() = %q, want TEST: test message", s)
	}
}

// TestWrap_NilCause sets nil cause (should not panic).
func TestWrap_NilCause_NoPanic(t *testing.T) {
	t.Parallel()
	err := Wrap(nil, "TEST", "message")
	if err == nil {
		t.Error("Wrap returned nil")
	}
	if err.Cause != nil {
		t.Errorf("expected nil Cause, got %v", err.Cause)
	}
}
