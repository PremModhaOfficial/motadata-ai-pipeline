// Package application implements task operations for incident-collab.
// [traces-to: US-INC-04.4.01, US-INC-04.4.02, US-INC-04.4.03, US-INC-04.4.04, US-INC-04.4.05, US-INC-04.4.06, US-INC-04.4.07]
package application

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"

	apperrors "github.com/motadata/platform/pkg/errors"
	"github.com/motadata/platform/pkg/tenant"
	"github.com/motadata/platform/services/incident-collab/internal/domain"
	"github.com/motadata/platform/services/incident-collab/internal/ports"
)

// TaskService orchestrates task operations.
type TaskService struct {
	domainSvc *domain.TaskService
	repo      ports.TaskRepository
	publisher ports.CollabPublisher
}

// NewTaskService creates a new TaskService.
func NewTaskService(repo ports.TaskRepository, publisher ports.CollabPublisher) *TaskService {
	return &TaskService{
		domainSvc: &domain.TaskService{},
		repo:      repo,
		publisher: publisher,
	}
}

// Create creates a new task.
// [traces-to: US-INC-04.4.01]
func (s *TaskService) Create(ctx context.Context, task *domain.Task) (*domain.Task, error) {
	tenantID, err := tenant.FromContext(ctx)
	if err != nil {
		return nil, fmt.Errorf("create task: %w", err)
	}

	task.ID = uuid.New().String()
	task.TenantID = tenantID
	task.Status = domain.TaskOpen
	task.CreatedBy = tenant.UserIDFromContext(ctx)
	task.Version = 1
	task.CreatedAt = time.Now().UTC()
	task.UpdatedAt = task.CreatedAt

	if err := task.Validate(); err != nil {
		return nil, apperrors.NewValidation("task", err.Error())
	}

	if err := s.repo.Create(ctx, task); err != nil {
		return nil, fmt.Errorf("create task: %w", err)
	}

	if s.publisher != nil {
		_ = s.publisher.PublishTaskCreated(ctx, task)
	}

	return task, nil
}

// Update modifies a task.
// [traces-to: US-INC-04.4.02]
func (s *TaskService) Update(ctx context.Context, id string, updates map[string]interface{}) (*domain.Task, error) {
	task, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("update task: %w", err)
	}

	if title, ok := updates["title"].(string); ok {
		task.Title = title
	}
	if desc, ok := updates["description"].(string); ok {
		task.Description = desc
	}
	if assignee, ok := updates["assignee_id"].(string); ok {
		task.AssigneeID = assignee
	}

	task.UpdatedAt = time.Now().UTC()
	task.Version++

	if err := s.repo.Update(ctx, task); err != nil {
		return nil, fmt.Errorf("update task: %w", err)
	}

	if s.publisher != nil {
		_ = s.publisher.PublishTaskUpdated(ctx, task)
	}

	return task, nil
}

// Delete removes a task.
// [traces-to: US-INC-04.4.03]
func (s *TaskService) Delete(ctx context.Context, id string) error {
	task, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return fmt.Errorf("delete task: %w", err)
	}

	if err := s.repo.Delete(ctx, id); err != nil {
		return fmt.Errorf("delete task: %w", err)
	}

	if s.publisher != nil {
		_ = s.publisher.PublishTaskDeleted(ctx, id, task.IncidentID, task.TenantID)
	}

	return nil
}

// Transition changes a task's status.
// [traces-to: US-INC-04.4.04]
func (s *TaskService) Transition(ctx context.Context, id string, newStatus domain.TaskStatus) (*domain.Task, error) {
	task, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("transition task: %w", err)
	}

	oldStatus := task.Status
	if err := s.domainSvc.ValidateTransition(oldStatus, newStatus); err != nil {
		return nil, &apperrors.AppError{
			Code:    apperrors.ErrInvalidTransition.Code,
			Message: err.Error(),
		}
	}

	task.Status = newStatus
	task.UpdatedAt = time.Now().UTC()
	task.Version++

	if err := s.repo.Update(ctx, task); err != nil {
		return nil, fmt.Errorf("transition task: %w", err)
	}

	if s.publisher != nil {
		_ = s.publisher.PublishTaskTransitioned(ctx, task, oldStatus, newStatus)
	}

	return task, nil
}

// List returns tasks for an incident.
// [traces-to: US-INC-04.4.05]
func (s *TaskService) List(ctx context.Context, incidentID string, statusFilter *domain.TaskStatus) ([]domain.Task, error) {
	return s.repo.ListByIncident(ctx, incidentID, statusFilter)
}
