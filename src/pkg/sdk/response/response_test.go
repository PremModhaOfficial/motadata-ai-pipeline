// [traces-to: sdk]
package response

import (
	"encoding/json"
	"testing"

	sdkerrors "github.com/motadata/platform/pkg/sdk/errors"
)

func TestOK(t *testing.T) {
	tests := []struct {
		name string
		data any
	}{
		{name: "string data", data: "hello"},
		{name: "map data", data: map[string]string{"id": "123"}},
		{name: "nil data", data: nil},
		{name: "slice data", data: []int{1, 2, 3}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			raw := OK(tt.data)
			var env Envelope
			if err := json.Unmarshal(raw, &env); err != nil {
				t.Fatalf("unmarshal error: %v", err)
			}
			if !env.Success {
				t.Error("expected success=true")
			}
			if env.Error != nil {
				t.Error("expected no error body")
			}
		})
	}
}

func TestOKPaginated(t *testing.T) {
	raw := OKPaginated([]string{"a", "b"}, "cursor-abc", 100)
	var env Envelope
	if err := json.Unmarshal(raw, &env); err != nil {
		t.Fatalf("unmarshal error: %v", err)
	}
	if !env.Success {
		t.Error("expected success=true")
	}
	if env.Meta == nil {
		t.Fatal("expected meta to be present")
	}
	if env.Meta.NextCursor != "cursor-abc" {
		t.Errorf("NextCursor = %q, want %q", env.Meta.NextCursor, "cursor-abc")
	}
	if env.Meta.Total != 100 {
		t.Errorf("Total = %d, want %d", env.Meta.Total, 100)
	}
}

func TestOKPaginated_NoCursor(t *testing.T) {
	raw := OKPaginated([]string{"a"}, "", 1)
	var env Envelope
	if err := json.Unmarshal(raw, &env); err != nil {
		t.Fatalf("unmarshal error: %v", err)
	}
	if env.Meta.NextCursor != "" {
		t.Errorf("NextCursor should be empty, got %q", env.Meta.NextCursor)
	}
}

func TestFail(t *testing.T) {
	tests := []struct {
		name     string
		err      *sdkerrors.AppError
		wantCode string
	}{
		{
			name:     "not found",
			err:      sdkerrors.ErrNotFound,
			wantCode: "NOT_FOUND",
		},
		{
			name:     "validation with details",
			err:      sdkerrors.WrapWithDetails(sdkerrors.ErrValidation, "FIELD_ERROR", "invalid field", map[string]any{"field": "title"}),
			wantCode: "FIELD_ERROR",
		},
		{
			name:     "nil error defaults to internal",
			err:      nil,
			wantCode: "INTERNAL_ERROR",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			raw := Fail(tt.err)
			var env Envelope
			if err := json.Unmarshal(raw, &env); err != nil {
				t.Fatalf("unmarshal error: %v", err)
			}
			if env.Success {
				t.Error("expected success=false")
			}
			if env.Error == nil {
				t.Fatal("expected error body")
			}
			if env.Error.Code != tt.wantCode {
				t.Errorf("Code = %q, want %q", env.Error.Code, tt.wantCode)
			}
		})
	}
}

func TestFailFromError(t *testing.T) {
	t.Run("AppError", func(t *testing.T) {
		raw := FailFromError(sdkerrors.ErrForbidden)
		var env Envelope
		if err := json.Unmarshal(raw, &env); err != nil {
			t.Fatalf("unmarshal error: %v", err)
		}
		if env.Error.Code != "FORBIDDEN" {
			t.Errorf("Code = %q, want FORBIDDEN", env.Error.Code)
		}
	})

	t.Run("plain error", func(t *testing.T) {
		raw := FailFromError(json.Unmarshal([]byte("invalid"), nil))
		var env Envelope
		if err := json.Unmarshal(raw, &env); err != nil {
			t.Fatalf("unmarshal error: %v", err)
		}
		if env.Error.Code != "INTERNAL_ERROR" {
			t.Errorf("Code = %q, want INTERNAL_ERROR", env.Error.Code)
		}
	})
}
