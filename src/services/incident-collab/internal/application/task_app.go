// Package application provides task use case orchestration.
// [traces-to: US-INC-04.4.01]
// [traces-to: US-INC-04.4.02]
// [traces-to: US-INC-04.4.03]
// [traces-to: US-INC-04.4.04]
// [traces-to: US-INC-04.4.05]
// [traces-to: US-INC-04.4.06]
// [traces-to: US-INC-04.4.07]
package application

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	sdkdb "github.com/motadata/platform/pkg/sdk/database"
	"github.com/motadata/platform/services/incident-collab/internal/domain"
	"github.com/motadata/platform/services/incident-collab/internal/ports"
)

// TaskAppService orchestrates incident task use cases.
type TaskAppService struct {
	pool      *pgxpool.Pool
	tasks     ports.TaskStorer
	publisher ports.EventPublisher
	domainSvc *domain.Service
}

// NewTaskAppService creates a new TaskAppService.
func NewTaskAppService(pool *pgxpool.Pool, tasks ports.TaskStorer, publisher ports.EventPublisher, domainSvc *domain.Service) *TaskAppService {
	return &TaskAppService{pool: pool, tasks: tasks, publisher: publisher, domainSvc: domainSvc}
}

// createTaskRequest is the JSON request body for creating a task.
type createTaskRequest struct {
	IncidentID  string `json:"incident_id"`
	Title       string `json:"title"`
	Description string `json:"description"`
	AssigneeID  string `json:"assignee_id"`
	DueDate     string `json:"due_date"`
	CreatedBy   string `json:"created_by"`
}

// Create adds a new task.
// [traces-to: US-INC-04.4.01]
func (s *TaskAppService) Create(ctx context.Context, schemaName, tenantID string, req json.RawMessage) (json.RawMessage, error) {
	var r createTaskRequest
	if err := json.Unmarshal(req, &r); err != nil {
		return nil, fmt.Errorf("unmarshal create task request: %w", err)
	}

	r.Title = strings.TrimSpace(r.Title)
	if r.Title == "" {
		return nil, domain.ErrTitleRequired
	}

	incidentID, err := uuid.Parse(r.IncidentID)
	if err != nil {
		return nil, fmt.Errorf("parse incident_id: %w", err)
	}
	createdBy, err := uuid.Parse(r.CreatedBy)
	if err != nil {
		return nil, fmt.Errorf("parse created_by: %w", err)
	}

	task := domain.NewTask(incidentID, createdBy, r.Title)
	task.Description = strings.TrimSpace(r.Description)

	if r.AssigneeID != "" {
		assigneeID, err := uuid.Parse(r.AssigneeID)
		if err != nil {
			return nil, fmt.Errorf("parse assignee_id: %w", err)
		}
		task.AssigneeID = &assigneeID
	}
	if r.DueDate != "" {
		dueDate, err := time.Parse("2006-01-02", r.DueDate)
		if err != nil {
			return nil, fmt.Errorf("parse due_date: %w", err)
		}
		task.DueDate = &dueDate
	}

	err = sdkdb.WithTenant(ctx, s.pool, schemaName, func(ctx context.Context, tx pgx.Tx) error {
		return s.tasks.Create(ctx, tx, task)
	})
	if err != nil {
		return nil, fmt.Errorf("create task: %w", err)
	}

	if s.publisher != nil {
		_ = s.publisher.PublishTaskCreated(ctx, tenantID, task)
	}

	data, err := json.Marshal(task)
	if err != nil {
		return nil, fmt.Errorf("marshal task: %w", err)
	}
	return data, nil
}

// updateTaskRequest is the JSON request body for updating a task.
type updateTaskRequest struct {
	Title       string `json:"title"`
	Description string `json:"description"`
	AssigneeID  string `json:"assignee_id"`
	DueDate     string `json:"due_date"`
	UpdatedBy   string `json:"updated_by"`
	Version     int    `json:"version"`
}

// Update modifies an existing task.
// [traces-to: US-INC-04.4.04]
// [traces-to: US-INC-04.4.06]
func (s *TaskAppService) Update(ctx context.Context, schemaName, tenantID string, id uuid.UUID, req json.RawMessage) (json.RawMessage, error) {
	var r updateTaskRequest
	if err := json.Unmarshal(req, &r); err != nil {
		return nil, fmt.Errorf("unmarshal update task request: %w", err)
	}

	r.Title = strings.TrimSpace(r.Title)
	if r.Title == "" {
		return nil, domain.ErrTitleRequired
	}

	updatedBy, err := uuid.Parse(r.UpdatedBy)
	if err != nil {
		return nil, fmt.Errorf("parse updated_by: %w", err)
	}

	task := &domain.Task{
		ID:          id,
		Title:       r.Title,
		Description: r.Description,
		UpdatedBy:   updatedBy,
		Version:     r.Version,
	}

	if r.AssigneeID != "" {
		assigneeID, err := uuid.Parse(r.AssigneeID)
		if err != nil {
			return nil, fmt.Errorf("parse assignee_id: %w", err)
		}
		task.AssigneeID = &assigneeID
	}
	if r.DueDate != "" {
		dueDate, err := time.Parse("2006-01-02", r.DueDate)
		if err != nil {
			return nil, fmt.Errorf("parse due_date: %w", err)
		}
		task.DueDate = &dueDate
	}

	err = sdkdb.WithTenant(ctx, s.pool, schemaName, func(ctx context.Context, tx pgx.Tx) error {
		// Read current task to get current status for the update.
		existing, getErr := s.tasks.GetByID(ctx, tx, id)
		if getErr != nil {
			return getErr
		}
		task.Status = existing.Status
		return s.tasks.Update(ctx, tx, task)
	})
	if err != nil {
		return nil, fmt.Errorf("update task: %w", err)
	}

	if s.publisher != nil {
		_ = s.publisher.PublishTaskUpdated(ctx, tenantID, task)
	}

	data, err := json.Marshal(task)
	if err != nil {
		return nil, fmt.Errorf("marshal task: %w", err)
	}
	return data, nil
}

// Delete soft-deletes a task.
// [traces-to: US-INC-04.4.03]
func (s *TaskAppService) Delete(ctx context.Context, schemaName, tenantID string, id uuid.UUID, version int) error {
	err := sdkdb.WithTenant(ctx, s.pool, schemaName, func(ctx context.Context, tx pgx.Tx) error {
		return s.tasks.SoftDelete(ctx, tx, id, version)
	})
	if err != nil {
		return err
	}
	if s.publisher != nil {
		_ = s.publisher.PublishTaskDeleted(ctx, tenantID, id)
	}
	return nil
}

// Transition changes task status with validation.
// [traces-to: US-INC-04.4.02]
func (s *TaskAppService) Transition(ctx context.Context, schemaName, tenantID string, id uuid.UUID, newStatus string) error {
	err := sdkdb.WithTenant(ctx, s.pool, schemaName, func(ctx context.Context, tx pgx.Tx) error {
		task, err := s.tasks.GetByID(ctx, tx, id)
		if err != nil {
			return fmt.Errorf("get task for transition: %w", err)
		}

		if err := s.domainSvc.ValidateTaskTransition(task.Status, newStatus); err != nil {
			return err
		}

		task.Status = newStatus
		return s.tasks.Update(ctx, tx, task)
	})
	if err != nil {
		return err
	}
	return nil
}

// ListByIncident returns tasks for an incident.
// [traces-to: US-INC-04.4.05]
func (s *TaskAppService) ListByIncident(ctx context.Context, schemaName string, incidentID uuid.UUID, queryJSON []byte) ([]byte, error) {
	var result []byte
	err := sdkdb.WithTenant(ctx, s.pool, schemaName, func(ctx context.Context, tx pgx.Tx) error {
		var err error
		result, err = s.tasks.ListByIncident(ctx, tx, incidentID, queryJSON)
		return err
	})
	return result, err
}

// CompletionPercentage returns (total, completed, percentage) for an incident's tasks.
// [traces-to: US-INC-04.4.07]
func (s *TaskAppService) CompletionPercentage(ctx context.Context, schemaName string, incidentID uuid.UUID) (total int, completed int, pct float64, err error) {
	err = sdkdb.WithTenant(ctx, s.pool, schemaName, func(ctx context.Context, tx pgx.Tx) error {
		var e error
		total, completed, e = s.tasks.CountByStatus(ctx, tx, incidentID)
		return e
	})
	if err != nil {
		return 0, 0, 0, err
	}
	if total == 0 {
		return 0, 0, 0, nil
	}
	pct = float64(completed) / float64(total) * 100
	return total, completed, pct, nil
}
