// Package application tests for task use cases.
// [traces-to: US-INC-04.4.01]
// [traces-to: US-INC-04.4.02]
// [traces-to: US-INC-04.4.07]
package application

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/google/uuid"
	"github.com/motadata/platform/services/incident-collab/internal/domain"
)

func TestTaskCreate_Validation(t *testing.T) {
	// [traces-to: US-INC-04.4.01]
	svc := &TaskAppService{}

	tests := []struct {
		name    string
		reqJSON string
		wantErr bool
		errCode string
	}{
		{
			name: "empty title returns error",
			reqJSON: `{"incident_id":"` + uuid.New().String() + `","created_by":"` + uuid.New().String() +
				`","title":"","description":"task desc"}`,
			wantErr: true,
			errCode: "TITLE_REQUIRED",
		},
		{
			name: "whitespace title returns error",
			reqJSON: `{"incident_id":"` + uuid.New().String() + `","created_by":"` + uuid.New().String() +
				`","title":"   ","description":"task desc"}`,
			wantErr: true,
			errCode: "TITLE_REQUIRED",
		},
		{
			name:    "invalid JSON returns error",
			reqJSON: `{bad`,
			wantErr: true,
		},
		{
			name: "invalid incident_id returns error",
			reqJSON: `{"incident_id":"bad","created_by":"` + uuid.New().String() +
				`","title":"Fix it"}`,
			wantErr: true,
		},
		{
			name: "invalid created_by returns error",
			reqJSON: `{"incident_id":"` + uuid.New().String() +
				`","created_by":"bad","title":"Fix it"}`,
			wantErr: true,
		},
		{
			name: "invalid assignee_id returns error",
			reqJSON: `{"incident_id":"` + uuid.New().String() + `","created_by":"` + uuid.New().String() +
				`","title":"Fix it","assignee_id":"bad"}`,
			wantErr: true,
		},
		{
			name: "invalid due_date returns error",
			reqJSON: `{"incident_id":"` + uuid.New().String() + `","created_by":"` + uuid.New().String() +
				`","title":"Fix it","due_date":"not-a-date"}`,
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := svc.Create(context.Background(), "t_abcd1234", "tenant-1", json.RawMessage(tt.reqJSON))
			if (err != nil) != tt.wantErr {
				t.Errorf("Create() error = %v, wantErr %v", err, tt.wantErr)
			}
			if tt.errCode != "" && err != nil && !stringContains(err.Error(), tt.errCode) {
				t.Errorf("expected error containing %q, got %q", tt.errCode, err.Error())
			}
		})
	}
}

func TestTaskStatusConstants(t *testing.T) {
	// [traces-to: US-INC-04.4.01]
	if domain.TaskStatusOpen != "open" {
		t.Errorf("expected TaskStatusOpen to be 'open', got %q", domain.TaskStatusOpen)
	}
	if domain.TaskStatusInProgress != "in_progress" {
		t.Errorf("expected TaskStatusInProgress to be 'in_progress', got %q", domain.TaskStatusInProgress)
	}
	if domain.TaskStatusCompleted != "completed" {
		t.Errorf("expected TaskStatusCompleted to be 'completed', got %q", domain.TaskStatusCompleted)
	}
}

func TestTaskAppService_Constructor(t *testing.T) {
	// [traces-to: US-INC-04.4.01]
	domainSvc := domain.NewService()
	svc := NewTaskAppService(nil, nil, nil, domainSvc)
	if svc == nil {
		t.Error("expected non-nil TaskAppService")
	}
}

func TestTaskUpdate_Validation(t *testing.T) {
	// [traces-to: US-INC-04.4.04]
	// [traces-to: US-INC-04.4.06]
	svc := &TaskAppService{}

	tests := []struct {
		name    string
		reqJSON string
		wantErr bool
		errCode string
	}{
		{
			name:    "empty title returns error",
			reqJSON: `{"title":"","updated_by":"` + uuid.New().String() + `","version":1}`,
			wantErr: true,
			errCode: "TITLE_REQUIRED",
		},
		{
			name:    "invalid updated_by returns error",
			reqJSON: `{"title":"Fix it","updated_by":"bad","version":1}`,
			wantErr: true,
		},
		{
			name:    "invalid assignee_id returns error",
			reqJSON: `{"title":"Fix it","updated_by":"` + uuid.New().String() + `","version":1,"assignee_id":"bad"}`,
			wantErr: true,
		},
		{
			name:    "invalid due_date returns error",
			reqJSON: `{"title":"Fix it","updated_by":"` + uuid.New().String() + `","version":1,"due_date":"not-a-date"}`,
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := svc.Update(context.Background(), "t_abcd1234", "tenant-1", uuid.New(), json.RawMessage(tt.reqJSON))
			if (err != nil) != tt.wantErr {
				t.Errorf("Update() error = %v, wantErr %v", err, tt.wantErr)
			}
			if tt.errCode != "" && err != nil && !stringContains(err.Error(), tt.errCode) {
				t.Errorf("expected error containing %q, got %q", tt.errCode, err.Error())
			}
		})
	}
}

func TestTaskCancelledStatus(t *testing.T) {
	// [traces-to: US-INC-04.4.02]
	if domain.TaskStatusCancelled != "cancelled" {
		t.Errorf("expected TaskStatusCancelled to be 'cancelled', got %q", domain.TaskStatusCancelled)
	}
}
