// Package domain contains the core business entities for the incident-collab-service.
// [traces-to: scaffold]
package domain

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

// Visibility constants for conversation entries.
const (
	VisibilityPublic   = "public"
	VisibilityInternal = "internal"
)

// ContentType constants for conversation entries.
const (
	ContentTypeText     = "text"
	ContentTypeHTML     = "html"
	ContentTypeMarkdown = "markdown"
)

// Task status constants.
const (
	TaskStatusOpen       = "open"
	TaskStatusInProgress = "in_progress"
	TaskStatusCompleted  = "completed"
)

// NotificationPref constants for watchlist entries.
const (
	NotifPrefAll           = "all"
	NotifPrefStatusChanges = "status_changes"
	NotifPrefMentions      = "mentions"
)

// ConversationEntry represents a public reply or internal note on an incident.
type ConversationEntry struct {
	ID          uuid.UUID       `json:"id" db:"id"`
	CreatedAt   time.Time       `json:"created_at" db:"created_at"`
	UpdatedAt   time.Time       `json:"updated_at" db:"updated_at"`
	CreatedBy   uuid.UUID       `json:"created_by" db:"created_by"`
	UpdatedBy   uuid.UUID       `json:"updated_by" db:"updated_by"`
	IsDeleted   bool            `json:"is_deleted" db:"is_deleted"`
	DeletedAt   *time.Time      `json:"deleted_at,omitempty" db:"deleted_at"`
	Version     int             `json:"version" db:"version"`
	IncidentID  uuid.UUID       `json:"incident_id" db:"incident_id"`
	AuthorID    uuid.UUID       `json:"author_id" db:"author_id"`
	Body        string          `json:"body" db:"body"`
	Visibility  string          `json:"visibility" db:"visibility"`
	ContentType string          `json:"content_type" db:"content_type"`
	EditedAt    *time.Time      `json:"edited_at,omitempty" db:"edited_at"`
	EditedBy    *uuid.UUID      `json:"edited_by,omitempty" db:"edited_by"`
	Attachments json.RawMessage `json:"attachments" db:"attachments"`
}

// NewConversationEntry creates a new ConversationEntry with defaults.
func NewConversationEntry(incidentID, authorID uuid.UUID, body, visibility string) *ConversationEntry {
	now := time.Now().UTC()
	return &ConversationEntry{
		ID:          uuid.New(),
		CreatedAt:   now,
		UpdatedAt:   now,
		CreatedBy:   authorID,
		UpdatedBy:   authorID,
		Version:     1,
		IncidentID:  incidentID,
		AuthorID:    authorID,
		Body:        body,
		Visibility:  visibility,
		ContentType: ContentTypeText,
		Attachments: json.RawMessage("[]"),
	}
}

// WorklogEntry represents a time entry for an incident.
type WorklogEntry struct {
	ID               uuid.UUID  `json:"id" db:"id"`
	CreatedAt        time.Time  `json:"created_at" db:"created_at"`
	UpdatedAt        time.Time  `json:"updated_at" db:"updated_at"`
	CreatedBy        uuid.UUID  `json:"created_by" db:"created_by"`
	UpdatedBy        uuid.UUID  `json:"updated_by" db:"updated_by"`
	IsDeleted        bool       `json:"is_deleted" db:"is_deleted"`
	DeletedAt        *time.Time `json:"deleted_at,omitempty" db:"deleted_at"`
	Version          int        `json:"version" db:"version"`
	IncidentID       uuid.UUID  `json:"incident_id" db:"incident_id"`
	AgentID          uuid.UUID  `json:"agent_id" db:"agent_id"`
	LoggedDate       time.Time  `json:"logged_date" db:"logged_date"`
	TimeSpentSeconds int        `json:"time_spent_seconds" db:"time_spent_seconds"`
	Description      string     `json:"description" db:"description"`
}

// NewWorklogEntry creates a new WorklogEntry.
func NewWorklogEntry(incidentID, agentID uuid.UUID, loggedDate time.Time, seconds int) *WorklogEntry {
	now := time.Now().UTC()
	return &WorklogEntry{
		ID:               uuid.New(),
		CreatedAt:        now,
		UpdatedAt:        now,
		CreatedBy:        agentID,
		UpdatedBy:        agentID,
		Version:          1,
		IncidentID:       incidentID,
		AgentID:          agentID,
		LoggedDate:       loggedDate,
		TimeSpentSeconds: seconds,
	}
}

// WatchlistEntry represents a watcher subscription for an incident.
type WatchlistEntry struct {
	ID               uuid.UUID  `json:"id" db:"id"`
	CreatedAt        time.Time  `json:"created_at" db:"created_at"`
	UpdatedAt        time.Time  `json:"updated_at" db:"updated_at"`
	CreatedBy        uuid.UUID  `json:"created_by" db:"created_by"`
	UpdatedBy        uuid.UUID  `json:"updated_by" db:"updated_by"`
	IsDeleted        bool       `json:"is_deleted" db:"is_deleted"`
	DeletedAt        *time.Time `json:"deleted_at,omitempty" db:"deleted_at"`
	Version          int        `json:"version" db:"version"`
	IncidentID       uuid.UUID  `json:"incident_id" db:"incident_id"`
	UserID           uuid.UUID  `json:"user_id" db:"user_id"`
	NotificationPref string     `json:"notification_pref" db:"notification_pref"`
}

// NewWatchlistEntry creates a new WatchlistEntry.
func NewWatchlistEntry(incidentID, userID, createdBy uuid.UUID) *WatchlistEntry {
	now := time.Now().UTC()
	return &WatchlistEntry{
		ID:               uuid.New(),
		CreatedAt:        now,
		UpdatedAt:        now,
		CreatedBy:        createdBy,
		UpdatedBy:        createdBy,
		Version:          1,
		IncidentID:       incidentID,
		UserID:           userID,
		NotificationPref: NotifPrefAll,
	}
}

// Task represents a sub-task for an incident.
type Task struct {
	ID          uuid.UUID  `json:"id" db:"id"`
	CreatedAt   time.Time  `json:"created_at" db:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at" db:"updated_at"`
	CreatedBy   uuid.UUID  `json:"created_by" db:"created_by"`
	UpdatedBy   uuid.UUID  `json:"updated_by" db:"updated_by"`
	IsDeleted   bool       `json:"is_deleted" db:"is_deleted"`
	DeletedAt   *time.Time `json:"deleted_at,omitempty" db:"deleted_at"`
	Version     int        `json:"version" db:"version"`
	IncidentID  uuid.UUID  `json:"incident_id" db:"incident_id"`
	Title       string     `json:"title" db:"title"`
	Description string     `json:"description" db:"description"`
	AssigneeID  *uuid.UUID `json:"assignee_id,omitempty" db:"assignee_id"`
	DueDate     *time.Time `json:"due_date,omitempty" db:"due_date"`
	Status      string     `json:"status" db:"status"`
}

// NewTask creates a new Task with default status.
func NewTask(incidentID, createdBy uuid.UUID, title string) *Task {
	now := time.Now().UTC()
	return &Task{
		ID:         uuid.New(),
		CreatedAt:  now,
		UpdatedAt:  now,
		CreatedBy:  createdBy,
		UpdatedBy:  createdBy,
		Version:    1,
		IncidentID: incidentID,
		Title:      title,
		Status:     TaskStatusOpen,
	}
}
