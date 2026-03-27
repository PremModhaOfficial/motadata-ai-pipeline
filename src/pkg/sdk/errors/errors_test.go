// [traces-to: sdk]
package errors

import (
	"errors"
	"fmt"
	"testing"
)

func TestAppError_Error(t *testing.T) {
	tests := []struct {
		name string
		err  *AppError
		want string
	}{
		{
			name: "without wrapped error",
			err:  &AppError{Code: "TEST", Message: "test message"},
			want: "TEST: test message",
		},
		{
			name: "with wrapped error",
			err:  &AppError{Code: "TEST", Message: "test message", Err: fmt.Errorf("root cause")},
			want: "TEST: test message: root cause",
		},
		{
			name: "sentinel error",
			err:  ErrNotFound,
			want: "NOT_FOUND: resource not found",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.err.Error(); got != tt.want {
				t.Errorf("Error() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestAppError_Unwrap(t *testing.T) {
	root := fmt.Errorf("root")
	err := &AppError{Code: "TEST", Message: "msg", Err: root}
	if err.Unwrap() != root {
		t.Error("Unwrap() did not return the root error")
	}

	noWrap := &AppError{Code: "TEST", Message: "msg"}
	if noWrap.Unwrap() != nil {
		t.Error("Unwrap() should return nil when no wrapped error")
	}
}

func TestWrap(t *testing.T) {
	tests := []struct {
		name       string
		err        error
		code       string
		message    string
		wantStatus int
	}{
		{
			name:       "wrap AppError preserves status",
			err:        ErrNotFound,
			code:       "INCIDENT_NOT_FOUND",
			message:    "incident not found",
			wantStatus: 404,
		},
		{
			name:       "wrap plain error defaults to 500",
			err:        fmt.Errorf("db error"),
			code:       "DB_ERROR",
			message:    "database failure",
			wantStatus: 500,
		},
		{
			name:       "wrap nested AppError",
			err:        Wrap(ErrValidation, "FIELD_INVALID", "field invalid"),
			code:       "REQUEST_INVALID",
			message:    "request invalid",
			wantStatus: 400,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := Wrap(tt.err, tt.code, tt.message)
			if got.Code != tt.code {
				t.Errorf("Wrap() code = %q, want %q", got.Code, tt.code)
			}
			if got.Message != tt.message {
				t.Errorf("Wrap() message = %q, want %q", got.Message, tt.message)
			}
			if got.Status != tt.wantStatus {
				t.Errorf("Wrap() status = %d, want %d", got.Status, tt.wantStatus)
			}
			if got.Err != tt.err {
				t.Error("Wrap() did not preserve underlying error")
			}
		})
	}
}

func TestWrapWithDetails(t *testing.T) {
	details := map[string]any{"field": "title", "reason": "too short"}
	got := WrapWithDetails(ErrValidation, "FIELD_INVALID", "field invalid", details)
	if got.Details["field"] != "title" {
		t.Error("WrapWithDetails() did not preserve details")
	}
}

func TestNew(t *testing.T) {
	err := New("CUSTOM", "custom error", 422)
	if err.Code != "CUSTOM" || err.Status != 422 || err.Err != nil {
		t.Errorf("New() = %+v, unexpected", err)
	}
}

func TestIs(t *testing.T) {
	tests := []struct {
		name   string
		err    error
		target *AppError
		want   bool
	}{
		{
			name:   "matching sentinel",
			err:    ErrNotFound,
			target: ErrNotFound,
			want:   true,
		},
		{
			name:   "wrapped sentinel matches by code",
			err:    Wrap(ErrNotFound, "NOT_FOUND", "custom message"),
			target: ErrNotFound,
			want:   true,
		},
		{
			name:   "different code does not match",
			err:    ErrValidation,
			target: ErrNotFound,
			want:   false,
		},
		{
			name:   "plain error does not match",
			err:    fmt.Errorf("plain"),
			target: ErrNotFound,
			want:   false,
		},
		{
			name:   "deeply wrapped matches",
			err:    fmt.Errorf("outer: %w", Wrap(ErrForbidden, "FORBIDDEN", "nope")),
			target: ErrForbidden,
			want:   true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Is(tt.err, tt.target); got != tt.want {
				t.Errorf("Is() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestFrom(t *testing.T) {
	t.Run("nil returns nil", func(t *testing.T) {
		if From(nil) != nil {
			t.Error("From(nil) should return nil")
		}
	})

	t.Run("AppError returned as-is", func(t *testing.T) {
		got := From(ErrNotFound)
		if got != ErrNotFound {
			t.Error("From(AppError) should return same pointer")
		}
	})

	t.Run("plain error wrapped as internal", func(t *testing.T) {
		plain := fmt.Errorf("oops")
		got := From(plain)
		if got.Code != "INTERNAL_ERROR" || got.Status != 500 {
			t.Errorf("From(plain) = %+v, expected internal error", got)
		}
		if !errors.Is(got, plain) {
			t.Error("From(plain) should wrap the original")
		}
	})
}
