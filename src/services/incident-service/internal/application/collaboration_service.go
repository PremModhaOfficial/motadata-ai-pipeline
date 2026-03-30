// Package application provides collaboration services for the incident service.
// [traces-to: US-INC-04.1.01, US-INC-04.1.02, US-INC-04.1.03, US-INC-04.1.04]
// [traces-to: US-INC-04.1.05, US-INC-04.1.06, US-INC-04.1.07, US-INC-04.1.08]
// [traces-to: US-INC-04.2.01, US-INC-04.2.02, US-INC-04.2.03, US-INC-04.2.04]
// [traces-to: US-INC-04.2.05, US-INC-04.2.06]
// [traces-to: US-INC-04.3.01, US-INC-04.3.02, US-INC-04.3.03, US-INC-04.3.04]
// [traces-to: US-INC-04.3.05, US-INC-04.3.06]
// [traces-to: US-INC-01.4.01, US-INC-01.4.02, US-INC-01.4.03, US-INC-01.4.04, US-INC-01.4.05]
package application

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/motadata/platform/pkg/errors"
	natspkg "github.com/motadata/platform/pkg/nats"
	"github.com/motadata/platform/services/incident-service/internal/domain"
	"github.com/motadata/platform/services/incident-service/internal/ports"
)

// CollaborationService handles conversations, worklogs, watchers, and audit listing.
type CollaborationService struct {
	conversationRepo ports.ConversationRepository
	worklogRepo      ports.WorklogRepository
	watcherRepo      ports.WatcherRepository
	taskRepo         ports.TaskRepository
	auditRepo        ports.AuditRepository
	linkRepo         ports.LinkRepository
	presetRepo       ports.FilterPresetRepository
	pub              ports.EventPublisher
}

// NewCollaborationService creates a new CollaborationService.
func NewCollaborationService(
	conversationRepo ports.ConversationRepository,
	worklogRepo ports.WorklogRepository,
	watcherRepo ports.WatcherRepository,
	taskRepo ports.TaskRepository,
	auditRepo ports.AuditRepository,
	linkRepo ports.LinkRepository,
	presetRepo ports.FilterPresetRepository,
	pub ports.EventPublisher,
) *CollaborationService {
	return &CollaborationService{
		conversationRepo: conversationRepo,
		worklogRepo:      worklogRepo,
		watcherRepo:      watcherRepo,
		taskRepo:         taskRepo,
		auditRepo:        auditRepo,
		linkRepo:         linkRepo,
		presetRepo:       presetRepo,
		pub:              pub,
	}
}

// AddConversation adds a conversation entry to an incident.
func (s *CollaborationService) AddConversation(ctx context.Context, tenantID string, data map[string]interface{}) ([]byte, error) {
	incidentID, _ := data["incident_id"].(string)
	if incidentID == "" {
		return nil, errors.ErrValidation.WithMessage("incident_id is required")
	}

	body, _ := data["body"].(string)
	if body == "" {
		return nil, domain.ErrConversationBodyEmpty
	}

	actorID := extractActorID(ctx)
	id := uuid.New().String()
	now := time.Now().UTC()

	data["id"] = id
	data["author_id"] = actorID
	data["is_deleted"] = false
	data["created_at"] = now
	data["updated_at"] = now

	result, err := s.conversationRepo.Add(ctx, tenantID, data)
	if err != nil {
		return nil, fmt.Errorf("add conversation: %w", err)
	}

	// Record audit entry
	isPrivate, _ := data["is_private"].(bool)
	auditData := map[string]interface{}{
		"id":          uuid.New().String(),
		"tenant_id":   tenantID,
		"incident_id": incidentID,
		"actor_id":    actorID,
		"action":      domain.AuditActionConversationAdded,
		"field_name":  "conversation",
		"old_value":   "",
		"new_value":   id,
		"change_type": domain.AuditActionConversationAdded,
		"created_at":  now,
	}
	_, _ = s.auditRepo.Create(ctx, tenantID, auditData)

	// Publish conversation.added event
	evt := &natspkg.NATSEvent{
		EventID:   uuid.New().String(),
		EventType: "incident.conversation.added",
		TenantID:  tenantID,
		ActorID:   actorID,
		Timestamp: now.Format(time.RFC3339),
		Payload: domain.ConversationAddedEvent{
			EntryID:    id,
			IncidentID: incidentID,
			TenantID:   tenantID,
			AuthorID:   actorID,
			IsPrivate:  isPrivate,
		},
	}
	eventSubject := natspkg.BuildEventSubject(tenantID, "incident", "conversation", "added")
	_ = s.pub.PublishEvent(ctx, eventSubject, evt)

	return result, nil
}

// EditConversation edits an existing conversation entry.
func (s *CollaborationService) EditConversation(ctx context.Context, tenantID, entryID string, data map[string]interface{}) ([]byte, error) {
	if entryID == "" {
		return nil, errors.ErrValidation.WithMessage("entry_id is required")
	}

	now := time.Now().UTC()
	data["updated_at"] = now

	result, err := s.conversationRepo.Edit(ctx, tenantID, entryID, data)
	if err != nil {
		return nil, fmt.Errorf("edit conversation: %w", err)
	}

	return result, nil
}

// DeleteConversation soft-deletes a conversation entry.
func (s *CollaborationService) DeleteConversation(ctx context.Context, tenantID, entryID string) error {
	if entryID == "" {
		return errors.ErrValidation.WithMessage("entry_id is required")
	}

	_, err := s.conversationRepo.Delete(ctx, tenantID, entryID)
	if err != nil {
		return fmt.Errorf("delete conversation: %w", err)
	}
	return nil
}

// ListConversations lists conversations for an incident with pagination.
func (s *CollaborationService) ListConversations(ctx context.Context, tenantID, incidentID string, page, pageSize int) ([]byte, error) {
	if incidentID == "" {
		return nil, errors.ErrValidation.WithMessage("incident_id is required")
	}
	return s.conversationRepo.List(ctx, tenantID, incidentID, page, pageSize)
}

// AddWorklog adds a worklog entry to an incident.
func (s *CollaborationService) AddWorklog(ctx context.Context, tenantID string, data map[string]interface{}) ([]byte, error) {
	incidentID, _ := data["incident_id"].(string)
	if incidentID == "" {
		return nil, errors.ErrValidation.WithMessage("incident_id is required")
	}

	timeSpent := intFromPayload(data, "time_spent")
	if timeSpent <= 0 {
		return nil, domain.ErrTimeSpentInvalid
	}

	actorID := extractActorID(ctx)
	id := uuid.New().String()
	now := time.Now().UTC()

	if _, ok := data["technician_id"]; !ok {
		data["technician_id"] = actorID
	}
	data["id"] = id
	data["is_deleted"] = false
	data["created_at"] = now
	data["updated_at"] = now

	result, err := s.worklogRepo.Add(ctx, tenantID, data)
	if err != nil {
		return nil, fmt.Errorf("add worklog: %w", err)
	}

	// Record audit entry
	auditData := map[string]interface{}{
		"id":          uuid.New().String(),
		"tenant_id":   tenantID,
		"incident_id": incidentID,
		"actor_id":    actorID,
		"action":      domain.AuditActionWorklogAdded,
		"field_name":  "worklog",
		"old_value":   "",
		"new_value":   fmt.Sprintf("%d minutes", timeSpent),
		"change_type": domain.AuditActionWorklogAdded,
		"created_at":  now,
	}
	_, _ = s.auditRepo.Create(ctx, tenantID, auditData)

	// Publish worklog.added event
	techID, _ := data["technician_id"].(string)
	evt := &natspkg.NATSEvent{
		EventID:   uuid.New().String(),
		EventType: "incident.worklog.added",
		TenantID:  tenantID,
		ActorID:   actorID,
		Timestamp: now.Format(time.RFC3339),
		Payload: domain.WorklogAddedEvent{
			EntryID:      id,
			IncidentID:   incidentID,
			TenantID:     tenantID,
			TechnicianID: techID,
			TimeSpent:    timeSpent,
		},
	}
	eventSubject := natspkg.BuildEventSubject(tenantID, "incident", "worklog", "added")
	_ = s.pub.PublishEvent(ctx, eventSubject, evt)

	return result, nil
}

// EditWorklog edits an existing worklog entry.
func (s *CollaborationService) EditWorklog(ctx context.Context, tenantID, entryID string, data map[string]interface{}) ([]byte, error) {
	if entryID == "" {
		return nil, errors.ErrValidation.WithMessage("entry_id is required")
	}

	now := time.Now().UTC()
	data["updated_at"] = now

	result, err := s.worklogRepo.Edit(ctx, tenantID, entryID, data)
	if err != nil {
		return nil, fmt.Errorf("edit worklog: %w", err)
	}

	return result, nil
}

// DeleteWorklog soft-deletes a worklog entry.
func (s *CollaborationService) DeleteWorklog(ctx context.Context, tenantID, entryID string) error {
	if entryID == "" {
		return errors.ErrValidation.WithMessage("entry_id is required")
	}

	_, err := s.worklogRepo.Delete(ctx, tenantID, entryID)
	if err != nil {
		return fmt.Errorf("delete worklog: %w", err)
	}
	return nil
}

// ListWorklogs lists worklogs for an incident with pagination.
func (s *CollaborationService) ListWorklogs(ctx context.Context, tenantID, incidentID string, page, pageSize int) ([]byte, error) {
	if incidentID == "" {
		return nil, errors.ErrValidation.WithMessage("incident_id is required")
	}
	return s.worklogRepo.List(ctx, tenantID, incidentID, page, pageSize)
}

// AddWatcher adds a user as a watcher of an incident.
func (s *CollaborationService) AddWatcher(ctx context.Context, tenantID, incidentID, userID string) ([]byte, error) {
	if incidentID == "" {
		return nil, errors.ErrValidation.WithMessage("incident_id is required")
	}
	if userID == "" {
		return nil, errors.ErrValidation.WithMessage("user_id is required")
	}

	id := uuid.New().String()
	now := time.Now().UTC()

	data := map[string]interface{}{
		"id":          id,
		"tenant_id":   tenantID,
		"incident_id": incidentID,
		"user_id":     userID,
		"created_at":  now,
	}

	result, err := s.watcherRepo.Add(ctx, tenantID, data)
	if err != nil {
		return nil, fmt.Errorf("add watcher: %w", err)
	}

	// Publish watcher.added event
	actorID := extractActorID(ctx)
	evt := &natspkg.NATSEvent{
		EventID:   uuid.New().String(),
		EventType: "incident.watcher.added",
		TenantID:  tenantID,
		ActorID:   actorID,
		Timestamp: now.Format(time.RFC3339),
		Payload: domain.WatcherAddedEvent{
			IncidentID: incidentID,
			TenantID:   tenantID,
			UserID:     userID,
		},
	}
	eventSubject := natspkg.BuildEventSubject(tenantID, "incident", "watcher", "added")
	_ = s.pub.PublishEvent(ctx, eventSubject, evt)

	return result, nil
}

// RemoveWatcher removes a user from the watchers list of an incident.
func (s *CollaborationService) RemoveWatcher(ctx context.Context, tenantID, incidentID, userID string) error {
	if incidentID == "" {
		return errors.ErrValidation.WithMessage("incident_id is required")
	}
	if userID == "" {
		return errors.ErrValidation.WithMessage("user_id is required")
	}

	_, err := s.watcherRepo.Remove(ctx, tenantID, incidentID, userID)
	if err != nil {
		return fmt.Errorf("remove watcher: %w", err)
	}

	// Publish watcher.removed event
	actorID := extractActorID(ctx)
	now := time.Now().UTC()
	evt := &natspkg.NATSEvent{
		EventID:   uuid.New().String(),
		EventType: "incident.watcher.removed",
		TenantID:  tenantID,
		ActorID:   actorID,
		Timestamp: now.Format(time.RFC3339),
		Payload: domain.WatcherRemovedEvent{
			IncidentID: incidentID,
			TenantID:   tenantID,
			UserID:     userID,
		},
	}
	eventSubject := natspkg.BuildEventSubject(tenantID, "incident", "watcher", "removed")
	_ = s.pub.PublishEvent(ctx, eventSubject, evt)

	return nil
}

// ListWatchers lists watchers for an incident.
func (s *CollaborationService) ListWatchers(ctx context.Context, tenantID, incidentID string) ([]byte, error) {
	if incidentID == "" {
		return nil, errors.ErrValidation.WithMessage("incident_id is required")
	}
	return s.watcherRepo.List(ctx, tenantID, incidentID)
}

// ListAudit lists audit entries for an incident.
func (s *CollaborationService) ListAudit(ctx context.Context, tenantID, incidentID string, page, pageSize int) ([]byte, error) {
	if incidentID == "" {
		return nil, errors.ErrValidation.WithMessage("incident_id is required")
	}
	return s.auditRepo.List(ctx, tenantID, incidentID, nil, page, pageSize)
}

// intFromPayload safely extracts an int from a map.
func intFromPayload(m map[string]interface{}, key string) int {
	v, ok := m[key]
	if !ok {
		return 0
	}
	switch val := v.(type) {
	case int:
		return val
	case int64:
		return int(val)
	case float64:
		return int(val)
	case uint64:
		return int(val)
	default:
		return 0
	}
}
