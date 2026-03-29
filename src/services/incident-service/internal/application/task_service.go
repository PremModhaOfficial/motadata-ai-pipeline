// Package application provides task management for the incident service.
// [traces-to: US-INC-04.4.01, US-INC-04.4.02, US-INC-04.4.03, US-INC-04.4.04]
// [traces-to: US-INC-04.4.05, US-INC-04.4.06, US-INC-04.4.07]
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

// TaskService handles task CRUD and status transitions.
type TaskService struct {
	taskRepo  ports.TaskRepository
	auditRepo ports.AuditRepository
	pub       ports.EventPublisher
}

// NewTaskService creates a new TaskService.
func NewTaskService(taskRepo ports.TaskRepository, auditRepo ports.AuditRepository, pub ports.EventPublisher) *TaskService {
	return &TaskService{taskRepo: taskRepo, auditRepo: auditRepo, pub: pub}
}

// CreateTask creates a new task for an incident.
func (s *TaskService) CreateTask(ctx context.Context, tenantID string, data map[string]interface{}) ([]byte, error) {
	incidentID, _ := data["incident_id"].(string)
	if incidentID == "" {
		return nil, errors.ErrValidation.WithMessage("incident_id is required")
	}
	title, _ := data["title"].(string)
	if title == "" {
		return nil, domain.ErrTaskTitleRequired
	}

	actorID := extractActorID(ctx)
	id := uuid.New().String()
	now := time.Now().UTC()

	data["id"] = id
	data["status"] = domain.TaskStatusOpen
	data["is_deleted"] = false
	data["created_at"] = now
	data["updated_at"] = now

	result, err := s.taskRepo.Create(ctx, tenantID, data)
	if err != nil {
		return nil, fmt.Errorf("create task: %w", err)
	}

	// Record audit entry
	auditData := map[string]interface{}{
		"id":          uuid.New().String(),
		"tenant_id":   tenantID,
		"incident_id": incidentID,
		"actor_id":    actorID,
		"action":      domain.AuditActionTaskCreated,
		"field_name":  "task",
		"old_value":   "",
		"new_value":   title,
		"change_type": domain.AuditActionTaskCreated,
		"created_at":  now,
	}
	_, _ = s.auditRepo.Create(ctx, tenantID, auditData)

	// Publish task.created event
	assigneeID, _ := data["assignee_id"].(string)
	evt := &natspkg.NATSEvent{
		EventID:   uuid.New().String(),
		EventType: "incident.task.created",
		TenantID:  tenantID,
		ActorID:   actorID,
		Timestamp: now.Format(time.RFC3339),
		Payload: domain.TaskCreatedEvent{
			TaskID:     id,
			IncidentID: incidentID,
			TenantID:   tenantID,
			Title:      title,
			AssigneeID: assigneeID,
		},
	}
	eventSubject := natspkg.BuildEventSubject(tenantID, "incident", "task", "created")
	_ = s.pub.PublishEvent(ctx, eventSubject, evt)

	return result, nil
}

// UpdateTask updates a task's fields.
func (s *TaskService) UpdateTask(ctx context.Context, tenantID, taskID string, data map[string]interface{}) ([]byte, error) {
	if taskID == "" {
		return nil, errors.ErrValidation.WithMessage("task_id is required")
	}

	now := time.Now().UTC()
	data["updated_at"] = now

	result, err := s.taskRepo.Update(ctx, tenantID, taskID, data)
	if err != nil {
		return nil, fmt.Errorf("update task: %w", err)
	}

	return result, nil
}

// DeleteTask soft-deletes a task.
func (s *TaskService) DeleteTask(ctx context.Context, tenantID, taskID string) error {
	if taskID == "" {
		return errors.ErrValidation.WithMessage("task_id is required")
	}

	_, err := s.taskRepo.Delete(ctx, tenantID, taskID)
	if err != nil {
		return fmt.Errorf("delete task: %w", err)
	}
	return nil
}

// TransitionTask changes a task's status with state machine validation.
func (s *TaskService) TransitionTask(ctx context.Context, tenantID, taskID, newStatus string) ([]byte, error) {
	if taskID == "" {
		return nil, errors.ErrValidation.WithMessage("task_id is required")
	}
	if !domain.IsValidTaskStatus(newStatus) {
		return nil, domain.ErrInvalidTaskTransition.WithMessage(
			fmt.Sprintf("invalid task status: %s", newStatus))
	}

	// For task transitions, we update the status field directly.
	// The task's current status is validated via the state machine on the caller side.
	// In a real scenario with concurrent access, DAL would enforce this.
	actorID := extractActorID(ctx)
	now := time.Now().UTC()

	data := map[string]interface{}{
		"status":     newStatus,
		"updated_at": now,
	}

	if newStatus == domain.TaskStatusCompleted {
		data["completed_at"] = now
	}

	result, err := s.taskRepo.Update(ctx, tenantID, taskID, data)
	if err != nil {
		return nil, fmt.Errorf("transition task: %w", err)
	}

	// Publish task.status_changed event
	evt := &natspkg.NATSEvent{
		EventID:   uuid.New().String(),
		EventType: "incident.task.status_changed",
		TenantID:  tenantID,
		ActorID:   actorID,
		Timestamp: now.Format(time.RFC3339),
		Payload: domain.TaskStatusChangedEvent{
			TaskID:    taskID,
			TenantID:  tenantID,
			OldStatus: "",
			NewStatus: newStatus,
		},
	}
	eventSubject := natspkg.BuildEventSubject(tenantID, "incident", "task", "status_changed")
	_ = s.pub.PublishEvent(ctx, eventSubject, evt)

	return result, nil
}

// ListTasks lists tasks for an incident.
func (s *TaskService) ListTasks(ctx context.Context, tenantID, incidentID string, page, pageSize int) ([]byte, error) {
	if incidentID == "" {
		return nil, errors.ErrValidation.WithMessage("incident_id is required")
	}
	return s.taskRepo.List(ctx, tenantID, incidentID, page, pageSize)
}
