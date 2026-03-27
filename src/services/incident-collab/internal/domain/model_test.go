// Package domain tests for incident-collab-service domain models.
// [traces-to: US-INC-04.1.01]
// [traces-to: US-INC-04.1.02]
// [traces-to: US-INC-04.1.05]
// [traces-to: US-INC-04.1.06]
// [traces-to: US-INC-04.1.08]
// [traces-to: US-INC-04.2.01]
// [traces-to: US-INC-04.3.01]
// [traces-to: US-INC-04.4.01]
// [traces-to: US-INC-04.4.02]
package domain

import (
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestNewConversationEntry(t *testing.T) {
	// [traces-to: US-INC-04.1.01]
	tests := []struct {
		name       string
		incidentID uuid.UUID
		authorID   uuid.UUID
		body       string
		visibility string
	}{
		{
			name:       "public reply",
			incidentID: uuid.New(),
			authorID:   uuid.New(),
			body:       "This is a public reply",
			visibility: VisibilityPublic,
		},
		{
			name:       "internal note",
			incidentID: uuid.New(),
			authorID:   uuid.New(),
			body:       "Internal only note",
			visibility: VisibilityInternal,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			entry := NewConversationEntry(tt.incidentID, tt.authorID, tt.body, tt.visibility)

			if entry.ID == uuid.Nil {
				t.Error("expected non-nil ID")
			}
			if entry.IncidentID != tt.incidentID {
				t.Errorf("expected incident_id %s, got %s", tt.incidentID, entry.IncidentID)
			}
			if entry.AuthorID != tt.authorID {
				t.Errorf("expected author_id %s, got %s", tt.authorID, entry.AuthorID)
			}
			if entry.Body != tt.body {
				t.Errorf("expected body %q, got %q", tt.body, entry.Body)
			}
			if entry.Visibility != tt.visibility {
				t.Errorf("expected visibility %q, got %q", tt.visibility, entry.Visibility)
			}
			if entry.ContentType != ContentTypeText {
				t.Errorf("expected content_type %q, got %q", ContentTypeText, entry.ContentType)
			}
			if entry.Version != 1 {
				t.Errorf("expected version 1, got %d", entry.Version)
			}
			if entry.IsDeleted {
				t.Error("expected is_deleted false")
			}
			if entry.CreatedAt.IsZero() {
				t.Error("expected non-zero created_at")
			}
		})
	}
}

func TestNewConversationEntry_InternalNote(t *testing.T) {
	// [traces-to: US-INC-04.1.02]
	entry := NewConversationEntry(uuid.New(), uuid.New(), "internal info", VisibilityInternal)
	if entry.Visibility != VisibilityInternal {
		t.Errorf("expected visibility %q, got %q", VisibilityInternal, entry.Visibility)
	}
}

func TestNewWorklogEntry(t *testing.T) {
	// [traces-to: US-INC-04.2.01]
	incidentID := uuid.New()
	agentID := uuid.New()
	loggedDate := time.Now().UTC()
	seconds := 3600

	entry := NewWorklogEntry(incidentID, agentID, loggedDate, seconds)

	if entry.ID == uuid.Nil {
		t.Error("expected non-nil ID")
	}
	if entry.IncidentID != incidentID {
		t.Errorf("expected incident_id %s, got %s", incidentID, entry.IncidentID)
	}
	if entry.AgentID != agentID {
		t.Errorf("expected agent_id %s, got %s", agentID, entry.AgentID)
	}
	if entry.TimeSpentSeconds != seconds {
		t.Errorf("expected time_spent_seconds %d, got %d", seconds, entry.TimeSpentSeconds)
	}
	if entry.Version != 1 {
		t.Errorf("expected version 1, got %d", entry.Version)
	}
}

func TestNewWatchlistEntry(t *testing.T) {
	// [traces-to: US-INC-04.3.01]
	incidentID := uuid.New()
	userID := uuid.New()
	createdBy := uuid.New()

	entry := NewWatchlistEntry(incidentID, userID, createdBy)

	if entry.ID == uuid.Nil {
		t.Error("expected non-nil ID")
	}
	if entry.IncidentID != incidentID {
		t.Errorf("expected incident_id %s, got %s", incidentID, entry.IncidentID)
	}
	if entry.UserID != userID {
		t.Errorf("expected user_id %s, got %s", userID, entry.UserID)
	}
	if entry.CreatedBy != createdBy {
		t.Errorf("expected created_by %s, got %s", createdBy, entry.CreatedBy)
	}
	if entry.NotificationPref != NotifPrefAll {
		t.Errorf("expected notification_pref %q, got %q", NotifPrefAll, entry.NotificationPref)
	}
}

func TestNewTask(t *testing.T) {
	// [traces-to: US-INC-04.4.01]
	incidentID := uuid.New()
	createdBy := uuid.New()
	title := "Fix the bug"

	task := NewTask(incidentID, createdBy, title)

	if task.ID == uuid.Nil {
		t.Error("expected non-nil ID")
	}
	if task.IncidentID != incidentID {
		t.Errorf("expected incident_id %s, got %s", incidentID, task.IncidentID)
	}
	if task.Title != title {
		t.Errorf("expected title %q, got %q", title, task.Title)
	}
	if task.Status != TaskStatusOpen {
		t.Errorf("expected status %q, got %q", TaskStatusOpen, task.Status)
	}
	if task.AssigneeID != nil {
		t.Error("expected nil assignee_id")
	}
	if task.DueDate != nil {
		t.Error("expected nil due_date")
	}
}

func TestValidateTaskTransition(t *testing.T) {
	// [traces-to: US-INC-04.4.02]
	svc := NewService()

	tests := []struct {
		name    string
		from    string
		to      string
		wantErr bool
	}{
		{"open to in_progress", TaskStatusOpen, TaskStatusInProgress, false},
		{"open to completed", TaskStatusOpen, TaskStatusCompleted, false},
		{"open to cancelled", TaskStatusOpen, TaskStatusCancelled, false},
		{"in_progress to completed", TaskStatusInProgress, TaskStatusCompleted, false},
		{"in_progress to open", TaskStatusInProgress, TaskStatusOpen, false},
		{"completed to open", TaskStatusCompleted, TaskStatusOpen, false},
		{"completed to in_progress", TaskStatusCompleted, TaskStatusInProgress, true},
		{"in_progress to cancelled", TaskStatusInProgress, TaskStatusCancelled, true},
		{"cancelled to open", TaskStatusCancelled, TaskStatusOpen, true},
		{"invalid from status", "invalid", TaskStatusOpen, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := svc.ValidateTaskTransition(tt.from, tt.to)
			if (err != nil) != tt.wantErr {
				t.Errorf("ValidateTaskTransition(%q, %q) error = %v, wantErr %v", tt.from, tt.to, err, tt.wantErr)
			}
		})
	}
}

func TestCanEditEntry(t *testing.T) {
	// [traces-to: US-INC-04.1.05]
	svc := NewService()
	authorID := uuid.New()
	otherUser := uuid.New()

	tests := []struct {
		name      string
		authorID  uuid.UUID
		editorID  uuid.UUID
		createdAt time.Time
		wantErr   error
	}{
		{
			name:      "author within window succeeds",
			authorID:  authorID,
			editorID:  authorID,
			createdAt: time.Now().Add(-5 * time.Minute),
			wantErr:   nil,
		},
		{
			name:      "non-author returns ErrNotAuthor",
			authorID:  authorID,
			editorID:  otherUser,
			createdAt: time.Now().Add(-5 * time.Minute),
			wantErr:   ErrNotAuthor,
		},
		{
			name:      "author outside window returns ErrEditWindowExpired",
			authorID:  authorID,
			editorID:  authorID,
			createdAt: time.Now().Add(-20 * time.Minute),
			wantErr:   ErrEditWindowExpired,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := svc.CanEditEntry(tt.authorID, tt.editorID, tt.createdAt)
			if tt.wantErr == nil && err != nil {
				t.Errorf("expected no error, got %v", err)
			}
			if tt.wantErr != nil && err != tt.wantErr {
				t.Errorf("expected error %v, got %v", tt.wantErr, err)
			}
		})
	}
}

func TestCanDeleteEntry(t *testing.T) {
	// [traces-to: US-INC-04.1.06]
	svc := NewService()
	authorID := uuid.New()
	otherUser := uuid.New()

	tests := []struct {
		name    string
		author  uuid.UUID
		actor   uuid.UUID
		isAdmin bool
		wantErr error
	}{
		{
			name:    "author can delete",
			author:  authorID,
			actor:   authorID,
			isAdmin: false,
			wantErr: nil,
		},
		{
			name:    "admin can delete",
			author:  authorID,
			actor:   otherUser,
			isAdmin: true,
			wantErr: nil,
		},
		{
			name:    "non-author non-admin fails",
			author:  authorID,
			actor:   otherUser,
			isAdmin: false,
			wantErr: ErrNotAuthorOrAdmin,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := svc.CanDeleteEntry(tt.author, tt.actor, tt.isAdmin)
			if tt.wantErr == nil && err != nil {
				t.Errorf("expected no error, got %v", err)
			}
			if tt.wantErr != nil && err != tt.wantErr {
				t.Errorf("expected error %v, got %v", tt.wantErr, err)
			}
		})
	}
}

func TestValidateVisibility(t *testing.T) {
	// [traces-to: US-INC-04.1.08]
	svc := NewService()

	tests := []struct {
		name       string
		visibility string
		wantErr    bool
	}{
		{"public is valid", VisibilityPublic, false},
		{"internal is valid", VisibilityInternal, false},
		{"empty is invalid", "", true},
		{"random is invalid", "secret", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := svc.ValidateVisibility(tt.visibility)
			if (err != nil) != tt.wantErr {
				t.Errorf("ValidateVisibility(%q) error = %v, wantErr %v", tt.visibility, err, tt.wantErr)
			}
		})
	}
}

func TestEditWindowDuration(t *testing.T) {
	// [traces-to: US-INC-04.1.05]
	if EditWindowDuration != 15*time.Minute {
		t.Errorf("expected EditWindowDuration to be 15 minutes, got %v", EditWindowDuration)
	}
}
