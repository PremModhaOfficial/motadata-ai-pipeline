// Package application tests for worklog use cases.
// [traces-to: US-INC-04.2.01]
// [traces-to: US-INC-04.2.02]
// [traces-to: US-INC-04.2.05]
// [traces-to: US-INC-04.2.06]
package application

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/motadata/platform/services/incident-collab/internal/domain"
)

func TestWorklogCreate_Validation(t *testing.T) {
	// [traces-to: US-INC-04.2.01]
	svc := &WorklogAppService{}

	tests := []struct {
		name    string
		reqJSON string
		wantErr bool
		errCode string
	}{
		{
			name: "zero time spent returns error",
			reqJSON: `{"incident_id":"` + uuid.New().String() + `","agent_id":"` + uuid.New().String() +
				`","time_spent_seconds":0,"description":"did work"}`,
			wantErr: true,
			errCode: "INVALID_TIME_SPENT",
		},
		{
			name: "negative time spent returns error",
			reqJSON: `{"incident_id":"` + uuid.New().String() + `","agent_id":"` + uuid.New().String() +
				`","time_spent_seconds":-60,"description":"did work"}`,
			wantErr: true,
			errCode: "INVALID_TIME_SPENT",
		},
		{
			name: "empty description returns error",
			reqJSON: `{"incident_id":"` + uuid.New().String() + `","agent_id":"` + uuid.New().String() +
				`","time_spent_seconds":3600,"description":""}`,
			wantErr: true,
		},
		{
			name:    "invalid JSON returns error",
			reqJSON: `{bad json`,
			wantErr: true,
		},
		{
			name: "invalid incident_id returns error",
			reqJSON: `{"incident_id":"bad","agent_id":"` + uuid.New().String() +
				`","time_spent_seconds":3600,"description":"work done"}`,
			wantErr: true,
		},
		{
			name: "invalid agent_id returns error",
			reqJSON: `{"incident_id":"` + uuid.New().String() +
				`","agent_id":"bad","time_spent_seconds":3600,"description":"work done"}`,
			wantErr: true,
		},
		{
			name: "invalid logged_date format returns error",
			reqJSON: `{"incident_id":"` + uuid.New().String() + `","agent_id":"` + uuid.New().String() +
				`","time_spent_seconds":3600,"description":"work","logged_date":"not-a-date"}`,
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

func TestWorklogUpdate_Validation(t *testing.T) {
	// [traces-to: US-INC-04.2.02]
	svc := &WorklogAppService{}

	tests := []struct {
		name    string
		reqJSON string
		wantErr bool
		errCode string
	}{
		{
			name:    "zero time spent returns error",
			reqJSON: `{"time_spent_seconds":0,"description":"work","updated_by":"` + uuid.New().String() + `","version":1}`,
			wantErr: true,
			errCode: "INVALID_TIME_SPENT",
		},
		{
			name:    "invalid updated_by returns error",
			reqJSON: `{"time_spent_seconds":3600,"description":"work","updated_by":"bad","version":1}`,
			wantErr: true,
		},
		{
			name:    "invalid logged_date returns error",
			reqJSON: `{"time_spent_seconds":3600,"description":"work","updated_by":"` + uuid.New().String() + `","version":1,"logged_date":"bad"}`,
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

func TestTimeRollupByDateRange_InvalidRange(t *testing.T) {
	// [traces-to: US-INC-04.2.06]
	svc := &WorklogAppService{}
	from := time.Date(2026, 3, 30, 0, 0, 0, 0, time.UTC)
	to := time.Date(2026, 3, 20, 0, 0, 0, 0, time.UTC) // before from

	_, err := svc.TimeRollupByDateRange(context.Background(), "t_abcd1234", uuid.New(), from, to)
	if err == nil {
		t.Error("expected error for invalid date range")
	}
	if !stringContains(err.Error(), "INVALID_DATE_RANGE") {
		t.Errorf("expected INVALID_DATE_RANGE error, got %v", err)
	}
}

func TestWorklogErrors(t *testing.T) {
	// [traces-to: US-INC-04.2.05]
	if domain.ErrInvalidTimeSpent == nil {
		t.Error("ErrInvalidTimeSpent should not be nil")
	}
	if domain.ErrInvalidDateRange == nil {
		t.Error("ErrInvalidDateRange should not be nil")
	}
}
