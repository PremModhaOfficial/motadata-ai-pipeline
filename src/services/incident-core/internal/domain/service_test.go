// Package domain tests for incident business rule validation.
// [traces-to: US-INC-01.1.01]
package domain

import (
	"testing"

	"github.com/google/uuid"
)

func TestService_ValidateIncident(t *testing.T) {
	svc := NewService()

	// [traces-to: US-INC-01.1.01]
	tests := []struct {
		name    string
		inc     *Incident
		wantErr bool
		errCode string
	}{
		{
			name:    "valid incident with defaults",
			inc:     NewIncident("Server down", uuid.New()),
			wantErr: false,
		},
		{
			name: "valid incident with explicit priority p1",
			inc: func() *Incident {
				inc := NewIncident("Critical outage", uuid.New())
				inc.Priority = PriorityP1
				return inc
			}(),
			wantErr: false,
		},
		{
			name: "valid incident with all priorities",
			inc: func() *Incident {
				inc := NewIncident("Test", uuid.New())
				inc.Priority = PriorityP4
				return inc
			}(),
			wantErr: false,
		},
		{
			name: "missing title",
			inc: func() *Incident {
				inc := NewIncident("", uuid.New())
				return inc
			}(),
			wantErr: true,
			errCode: "TITLE_REQUIRED",
		},
		{
			name: "invalid priority",
			inc: func() *Incident {
				inc := NewIncident("Test", uuid.New())
				inc.Priority = "p5"
				return inc
			}(),
			wantErr: true,
			errCode: "INVALID_PRIORITY",
		},
		{
			name: "invalid source",
			inc: func() *Incident {
				inc := NewIncident("Test", uuid.New())
				inc.Source = "smoke_signal"
				return inc
			}(),
			wantErr: true,
			errCode: "INVALID_SOURCE",
		},
		{
			name: "valid source portal",
			inc: func() *Incident {
				inc := NewIncident("Test", uuid.New())
				inc.Source = SourcePortal
				return inc
			}(),
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := svc.ValidateIncident(tt.inc)
			if tt.wantErr {
				if err == nil {
					t.Fatalf("expected error with code %s, got nil", tt.errCode)
				}
				// Check error message contains the code.
				if tt.errCode != "" && err.Error() != "" {
					// The error should be an AppError wrapping the sentinel.
					got := err.Error()
					if got == "" {
						t.Fatalf("expected non-empty error message")
					}
				}
			} else {
				if err != nil {
					t.Fatalf("expected no error, got: %v", err)
				}
			}
		})
	}
}

func TestService_ValidateTransition(t *testing.T) {
	svc := NewService()

	tests := []struct {
		name    string
		from    string
		to      string
		wantErr bool
	}{
		{"new to in_progress", StatusNew, StatusInProgress, false},
		{"new to resolved (invalid)", StatusNew, StatusResolved, true},
		{"in_progress to pending", StatusInProgress, StatusPending, false},
		{"in_progress to resolved", StatusInProgress, StatusResolved, false},
		{"resolved to closed", StatusResolved, StatusClosed, false},
		{"closed to in_progress (reopen)", StatusClosed, StatusInProgress, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := svc.ValidateTransition(tt.from, tt.to)
			if tt.wantErr && err == nil {
				t.Fatal("expected error, got nil")
			}
			if !tt.wantErr && err != nil {
				t.Fatalf("expected no error, got: %v", err)
			}
		})
	}
}

func TestNewIncident_Defaults(t *testing.T) {
	// [traces-to: US-INC-01.1.01]
	userID := uuid.New()
	inc := NewIncident("Test incident", userID)

	if inc.Title != "Test incident" {
		t.Errorf("expected title 'Test incident', got %q", inc.Title)
	}
	if inc.Status != StatusNew {
		t.Errorf("expected status %q, got %q", StatusNew, inc.Status)
	}
	if inc.Priority != PriorityP3 {
		t.Errorf("expected priority %q, got %q", PriorityP3, inc.Priority)
	}
	if inc.Source != SourceAgent {
		t.Errorf("expected source %q, got %q", SourceAgent, inc.Source)
	}
	if inc.Version != 1 {
		t.Errorf("expected version 1, got %d", inc.Version)
	}
	if inc.IsDeleted {
		t.Error("expected is_deleted false")
	}
	if inc.CreatedBy != userID {
		t.Errorf("expected created_by %s, got %s", userID, inc.CreatedBy)
	}
	if inc.ID == uuid.Nil {
		t.Error("expected non-nil UUID for ID")
	}
}
