// Package domain provides domain-level business rule validation for incident-collab-service.
// [traces-to: scaffold]
// [traces-to: US-INC-04.1.05]
// [traces-to: US-INC-04.1.06]
// [traces-to: US-INC-04.1.08]
// [traces-to: US-INC-04.4.02]
package domain

import (
	"fmt"
	"time"

	"github.com/google/uuid"
)

// TaskStatusCancelled represents a cancelled task.
const TaskStatusCancelled = "cancelled"

// EditWindowDuration is the maximum time after creation during which an entry can be edited.
const EditWindowDuration = 15 * time.Minute

// ValidTaskTransitions defines the allowed task status transitions.
// open -> in_progress, open -> completed, open -> cancelled
// in_progress -> completed, in_progress -> open
// completed -> open
var ValidTaskTransitions = map[string][]string{
	TaskStatusOpen:       {TaskStatusInProgress, TaskStatusCompleted, TaskStatusCancelled},
	TaskStatusInProgress: {TaskStatusOpen, TaskStatusCompleted},
	TaskStatusCompleted:  {TaskStatusOpen},
}

// Service provides domain-level validation.
type Service struct{}

// NewService creates a new domain Service.
func NewService() *Service {
	return &Service{}
}

// ValidateTaskTransition checks whether a task status transition is allowed.
func (s *Service) ValidateTaskTransition(currentStatus, newStatus string) error {
	allowed, ok := ValidTaskTransitions[currentStatus]
	if !ok {
		return fmt.Errorf("validate task transition: %w", ErrInvalidTaskTransition)
	}
	for _, a := range allowed {
		if a == newStatus {
			return nil
		}
	}
	return fmt.Errorf("task transition from %s to %s: %w", currentStatus, newStatus, ErrInvalidTaskTransition)
}

// CanEditEntry checks if the given user can edit the entry within the edit window.
func (s *Service) CanEditEntry(authorID, editorID uuid.UUID, createdAt time.Time) error {
	if authorID != editorID {
		return ErrNotAuthor
	}
	if time.Since(createdAt) > EditWindowDuration {
		return ErrEditWindowExpired
	}
	return nil
}

// CanDeleteEntry checks if the given user can delete the entry (author or admin).
func (s *Service) CanDeleteEntry(authorID, actorID uuid.UUID, isAdmin bool) error {
	if authorID != actorID && !isAdmin {
		return ErrNotAuthorOrAdmin
	}
	return nil
}

// ValidateVisibility checks that visibility is a valid value.
func (s *Service) ValidateVisibility(visibility string) error {
	if visibility != VisibilityPublic && visibility != VisibilityInternal {
		return ErrInvalidVisibility
	}
	return nil
}
