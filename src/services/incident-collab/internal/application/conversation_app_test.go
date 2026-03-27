// Package application tests for conversation use cases.
// [traces-to: US-INC-04.1.01]
// [traces-to: US-INC-04.1.02]
// [traces-to: US-INC-04.1.05]
// [traces-to: US-INC-04.1.06]
// [traces-to: US-INC-04.1.08]
package application

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/google/uuid"
	"github.com/motadata/platform/services/incident-collab/internal/domain"
)

func TestConversationCreate_Validation(t *testing.T) {
	// [traces-to: US-INC-04.1.01]
	svc := &ConversationAppService{}

	tests := []struct {
		name    string
		reqJSON string
		wantErr bool
		errMsg  string
	}{
		{
			name:    "empty body returns error",
			reqJSON: `{"incident_id":"` + uuid.New().String() + `","author_id":"` + uuid.New().String() + `","body":"","visibility":"public"}`,
			wantErr: true,
			errMsg:  "BODY_REQUIRED",
		},
		{
			name:    "whitespace body returns error",
			reqJSON: `{"incident_id":"` + uuid.New().String() + `","author_id":"` + uuid.New().String() + `","body":"   ","visibility":"public"}`,
			wantErr: true,
			errMsg:  "BODY_REQUIRED",
		},
		{
			name:    "invalid incident_id returns error",
			reqJSON: `{"incident_id":"not-a-uuid","author_id":"` + uuid.New().String() + `","body":"hello","visibility":"public"}`,
			wantErr: true,
		},
		{
			name:    "invalid author_id returns error",
			reqJSON: `{"incident_id":"` + uuid.New().String() + `","author_id":"not-a-uuid","body":"hello","visibility":"public"}`,
			wantErr: true,
		},
		{
			name:    "invalid visibility returns error",
			reqJSON: `{"incident_id":"` + uuid.New().String() + `","author_id":"` + uuid.New().String() + `","body":"hello","visibility":"secret"}`,
			wantErr: true,
		},
		{
			name:    "invalid JSON returns error",
			reqJSON: `{invalid`,
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := svc.Create(context.Background(), "t_abcd1234", "tenant-1", json.RawMessage(tt.reqJSON))
			if (err != nil) != tt.wantErr {
				t.Errorf("Create() error = %v, wantErr %v", err, tt.wantErr)
			}
			if tt.errMsg != "" && err != nil {
				if !stringContains(err.Error(), tt.errMsg) {
					t.Errorf("expected error containing %q, got %q", tt.errMsg, err.Error())
				}
			}
		})
	}
}

func TestConversationCreate_InternalNoteVisibility(t *testing.T) {
	// [traces-to: US-INC-04.1.02]
	// Verify that "internal" visibility is a valid constant and NewConversationEntry accepts it.
	entry := domain.NewConversationEntry(uuid.New(), uuid.New(), "internal info", domain.VisibilityInternal)
	if entry.Visibility != domain.VisibilityInternal {
		t.Errorf("expected visibility %q, got %q", domain.VisibilityInternal, entry.Visibility)
	}
}

func TestConversationUpdate_Validation(t *testing.T) {
	// [traces-to: US-INC-04.1.05]
	svc := &ConversationAppService{}

	tests := []struct {
		name    string
		reqJSON string
		wantErr bool
		errMsg  string
	}{
		{
			name:    "empty body returns error",
			reqJSON: `{"body":"","updated_by":"` + uuid.New().String() + `","version":1}`,
			wantErr: true,
			errMsg:  "BODY_REQUIRED",
		},
		{
			name:    "invalid updated_by returns error",
			reqJSON: `{"body":"hello","updated_by":"bad","version":1}`,
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := svc.Update(context.Background(), "t_abcd1234", "tenant-1", uuid.New(), json.RawMessage(tt.reqJSON))
			if (err != nil) != tt.wantErr {
				t.Errorf("Update() error = %v, wantErr %v", err, tt.wantErr)
			}
			if tt.errMsg != "" && err != nil {
				if !stringContains(err.Error(), tt.errMsg) {
					t.Errorf("expected error containing %q, got %q", tt.errMsg, err.Error())
				}
			}
		})
	}
}

func TestConversationDelete_Validation(t *testing.T) {
	// [traces-to: US-INC-04.1.06]
	svc := &ConversationAppService{}

	tests := []struct {
		name    string
		reqJSON string
		wantErr bool
	}{
		{
			name:    "invalid actor_id returns error",
			reqJSON: `{"actor_id":"bad","is_admin":false,"version":1}`,
			wantErr: true,
		},
		{
			name:    "invalid JSON returns error",
			reqJSON: `{bad`,
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := svc.Delete(context.Background(), "t_abcd1234", "tenant-1", uuid.New(), json.RawMessage(tt.reqJSON))
			if (err != nil) != tt.wantErr {
				t.Errorf("Delete() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestConversationToggleVisibility_Validation(t *testing.T) {
	// [traces-to: US-INC-04.1.08]
	domainSvc := domain.NewService()
	svc := &ConversationAppService{domainSvc: domainSvc}

	tests := []struct {
		name    string
		reqJSON string
		wantErr bool
		errMsg  string
	}{
		{
			name:    "invalid visibility returns error",
			reqJSON: `{"new_visibility":"secret","version":1}`,
			wantErr: true,
			errMsg:  "INVALID_VISIBILITY",
		},
		{
			name:    "invalid JSON returns error",
			reqJSON: `{bad`,
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := svc.ToggleVisibility(context.Background(), "t_abcd1234", "tenant-1", uuid.New(), json.RawMessage(tt.reqJSON))
			if (err != nil) != tt.wantErr {
				t.Errorf("ToggleVisibility() error = %v, wantErr %v", err, tt.wantErr)
			}
			if tt.errMsg != "" && err != nil {
				if !stringContains(err.Error(), tt.errMsg) {
					t.Errorf("expected error containing %q, got %q", tt.errMsg, err.Error())
				}
			}
		})
	}
}

func TestConversationVisibilityConstants(t *testing.T) {
	// [traces-to: US-INC-04.1.01]
	if domain.VisibilityPublic != "public" {
		t.Errorf("expected VisibilityPublic to be 'public', got %q", domain.VisibilityPublic)
	}
	if domain.VisibilityInternal != "internal" {
		t.Errorf("expected VisibilityInternal to be 'internal', got %q", domain.VisibilityInternal)
	}
}

func TestConversationAppService_Constructor(t *testing.T) {
	// [traces-to: US-INC-04.1.01]
	domainSvc := domain.NewService()
	svc := NewConversationAppService(nil, nil, nil, domainSvc)
	if svc == nil {
		t.Error("expected non-nil ConversationAppService")
	}
}

func stringContains(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
