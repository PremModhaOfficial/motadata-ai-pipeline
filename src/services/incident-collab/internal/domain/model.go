// Package domain contains the core domain models for incident-collab.
// [traces-to: US-INC-04.1.01, US-INC-04.2.01, US-INC-04.3.01, US-INC-04.4.01]
package domain

import (
	"fmt"
	"time"
)

// ConversationEntry represents a reply or internal note on an incident.
// [traces-to: US-INC-04.1.01, US-INC-04.1.02, US-INC-04.1.03, US-INC-04.1.04, US-INC-04.1.05, US-INC-04.1.06, US-INC-04.1.07, US-INC-04.1.08]
type ConversationEntry struct {
	ID         string    `json:"id" msgpack:"id"`
	TenantID   string    `json:"tenant_id" msgpack:"tenant_id"`
	IncidentID string    `json:"incident_id" msgpack:"incident_id"`
	EntryType  EntryType `json:"entry_type" msgpack:"entry_type"`
	Content    string    `json:"content" msgpack:"content"`
	AuthorID   string    `json:"author_id" msgpack:"author_id"`
	IsEdited   bool      `json:"is_edited" msgpack:"is_edited"`
	IsDeleted  bool      `json:"is_deleted" msgpack:"is_deleted"`
	Version    int       `json:"version" msgpack:"version"`
	CreatedAt  time.Time `json:"created_at" msgpack:"created_at"`
	UpdatedAt  time.Time `json:"updated_at" msgpack:"updated_at"`
}

// Validate checks required fields on a conversation entry.
func (c *ConversationEntry) Validate() error {
	if c.TenantID == "" {
		return &ValidationError{Field: "tenant_id", Reason: "is required"}
	}
	if c.IncidentID == "" {
		return &ValidationError{Field: "incident_id", Reason: "is required"}
	}
	if c.Content == "" {
		return &ValidationError{Field: "content", Reason: "is required"}
	}
	if !c.EntryType.IsValid() {
		return &ValidationError{Field: "entry_type", Reason: fmt.Sprintf("invalid entry type: %s", c.EntryType)}
	}
	return nil
}

// EntryType distinguishes public replies from internal notes.
type EntryType string

const (
	EntryPublicReply  EntryType = "PublicReply"
	EntryInternalNote EntryType = "InternalNote"
)

// IsValid checks if an EntryType is recognized.
func (et EntryType) IsValid() bool {
	return et == EntryPublicReply || et == EntryInternalNote
}

// WorklogEntry records time spent on an incident.
// [traces-to: US-INC-04.2.01, US-INC-04.2.02, US-INC-04.2.03, US-INC-04.2.04, US-INC-04.2.05, US-INC-04.2.06]
type WorklogEntry struct {
	ID          string    `json:"id" msgpack:"id"`
	TenantID    string    `json:"tenant_id" msgpack:"tenant_id"`
	IncidentID  string    `json:"incident_id" msgpack:"incident_id"`
	Hours       int       `json:"hours" msgpack:"hours"`
	Minutes     int       `json:"minutes" msgpack:"minutes"`
	WorkDate    time.Time `json:"work_date" msgpack:"work_date"`
	Description string    `json:"description" msgpack:"description"`
	AgentID     string    `json:"agent_id" msgpack:"agent_id"`
	Version     int       `json:"version" msgpack:"version"`
	CreatedAt   time.Time `json:"created_at" msgpack:"created_at"`
	UpdatedAt   time.Time `json:"updated_at" msgpack:"updated_at"`
}

// Validate checks required fields on a worklog entry.
func (w *WorklogEntry) Validate() error {
	if w.TenantID == "" {
		return &ValidationError{Field: "tenant_id", Reason: "is required"}
	}
	if w.IncidentID == "" {
		return &ValidationError{Field: "incident_id", Reason: "is required"}
	}
	if w.Hours < 0 {
		return &ValidationError{Field: "hours", Reason: "must be non-negative"}
	}
	if w.Minutes < 0 || w.Minutes >= 60 {
		return &ValidationError{Field: "minutes", Reason: "must be between 0 and 59"}
	}
	if w.Hours == 0 && w.Minutes == 0 {
		return &ValidationError{Field: "hours", Reason: "total time must be greater than zero"}
	}
	return nil
}

// Watcher represents a user watching an incident for notifications.
// [traces-to: US-INC-04.3.01, US-INC-04.3.02, US-INC-04.3.03, US-INC-04.3.04, US-INC-04.3.05, US-INC-04.3.06]
type Watcher struct {
	ID         string    `json:"id" msgpack:"id"`
	TenantID   string    `json:"tenant_id" msgpack:"tenant_id"`
	IncidentID string    `json:"incident_id" msgpack:"incident_id"`
	UserID     string    `json:"user_id" msgpack:"user_id"`
	CreatedAt  time.Time `json:"created_at" msgpack:"created_at"`
}

// Task represents an action item linked to an incident.
// [traces-to: US-INC-04.4.01, US-INC-04.4.02, US-INC-04.4.03, US-INC-04.4.04, US-INC-04.4.05, US-INC-04.4.06, US-INC-04.4.07]
type Task struct {
	ID          string     `json:"id" msgpack:"id"`
	TenantID    string     `json:"tenant_id" msgpack:"tenant_id"`
	IncidentID  string     `json:"incident_id" msgpack:"incident_id"`
	Title       string     `json:"title" msgpack:"title"`
	Description string     `json:"description" msgpack:"description"`
	AssigneeID  string     `json:"assignee_id,omitempty" msgpack:"assignee_id"`
	DueDate     *time.Time `json:"due_date,omitempty" msgpack:"due_date"`
	Status      TaskStatus `json:"status" msgpack:"status"`
	Version     int        `json:"version" msgpack:"version"`
	CreatedAt   time.Time  `json:"created_at" msgpack:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at" msgpack:"updated_at"`
	CreatedBy   string     `json:"created_by" msgpack:"created_by"`
}

// Validate checks required fields on a task.
func (t *Task) Validate() error {
	if t.TenantID == "" {
		return &ValidationError{Field: "tenant_id", Reason: "is required"}
	}
	if t.IncidentID == "" {
		return &ValidationError{Field: "incident_id", Reason: "is required"}
	}
	if t.Title == "" {
		return &ValidationError{Field: "title", Reason: "is required"}
	}
	return nil
}

// TaskStatus represents the lifecycle state of a task.
type TaskStatus string

const (
	TaskOpen       TaskStatus = "Open"
	TaskInProgress TaskStatus = "InProgress"
	TaskCompleted  TaskStatus = "Completed"
)

// ValidTaskTransitions defines the state machine for task status.
var ValidTaskTransitions = map[TaskStatus][]TaskStatus{
	TaskOpen:       {TaskInProgress, TaskCompleted},
	TaskInProgress: {TaskCompleted, TaskOpen},
	TaskCompleted:  {TaskOpen},
}

// CanTransitionTo checks if a task status transition is valid.
func (s TaskStatus) CanTransitionTo(target TaskStatus) bool {
	allowed, ok := ValidTaskTransitions[s]
	if !ok {
		return false
	}
	for _, a := range allowed {
		if a == target {
			return true
		}
	}
	return false
}

// ConversationService provides domain-level conversation operations.
type ConversationService struct{}

// FilterByVisibility filters entries based on user roles.
// [traces-to: US-INC-04.1.08]
func (s *ConversationService) FilterByVisibility(entries []ConversationEntry, roles []string) []ConversationEntry {
	isAgent := false
	for _, r := range roles {
		if r == "agent" || r == "admin" {
			isAgent = true
			break
		}
	}
	if isAgent {
		return entries
	}
	// End users cannot see internal notes
	filtered := make([]ConversationEntry, 0, len(entries))
	for _, e := range entries {
		if e.EntryType == EntryPublicReply {
			filtered = append(filtered, e)
		}
	}
	return filtered
}

// WorklogService provides domain-level worklog operations.
type WorklogService struct{}

// CalculateTotal computes total hours and minutes from worklog entries.
func (s *WorklogService) CalculateTotal(entries []WorklogEntry) (totalHours, totalMinutes int) {
	for _, e := range entries {
		totalHours += e.Hours
		totalMinutes += e.Minutes
	}
	totalHours += totalMinutes / 60
	totalMinutes = totalMinutes % 60
	return
}

// TaskService provides domain-level task operations.
type TaskService struct{}

// ValidateTransition checks if a task status transition is valid.
func (s *TaskService) ValidateTransition(current, target TaskStatus) error {
	if !current.CanTransitionTo(target) {
		return &ValidationError{
			Field:  "status",
			Reason: fmt.Sprintf("cannot transition from %s to %s", current, target),
		}
	}
	return nil
}

// ValidationError represents a domain validation failure.
type ValidationError struct {
	Field  string
	Reason string
}

func (e *ValidationError) Error() string {
	return "validation: " + e.Field + " " + e.Reason
}
