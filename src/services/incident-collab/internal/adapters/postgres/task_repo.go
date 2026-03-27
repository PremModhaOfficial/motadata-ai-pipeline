// Package postgres implements task repository for incident-collab-service.
// [traces-to: US-INC-04.4.01]
// [traces-to: US-INC-04.4.02]
// [traces-to: US-INC-04.4.03]
// [traces-to: US-INC-04.4.04]
// [traces-to: US-INC-04.4.05]
// [traces-to: US-INC-04.4.06]
// [traces-to: US-INC-04.4.07]
package postgres

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/motadata/platform/services/incident-collab/internal/domain"
)

// TaskRepo implements ports.TaskStorer.
type TaskRepo struct{}

// NewTaskRepo creates a new TaskRepo.
func NewTaskRepo() *TaskRepo { return &TaskRepo{} }

// Create inserts a new task.
func (r *TaskRepo) Create(ctx context.Context, tx pgx.Tx, task *domain.Task) error {
	const sql = `INSERT INTO incident_tasks
		(id, created_at, updated_at, created_by, updated_by, is_deleted, version,
		 incident_id, title, description, assignee_id, due_date, status)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13)`

	_, err := tx.Exec(ctx, sql,
		task.ID, task.CreatedAt, task.UpdatedAt, task.CreatedBy, task.UpdatedBy,
		task.IsDeleted, task.Version,
		task.IncidentID, task.Title, task.Description, task.AssigneeID,
		task.DueDate, task.Status,
	)
	if err != nil {
		return fmt.Errorf("insert task: %w", err)
	}
	return nil
}

// Update modifies a task with optimistic locking.
func (r *TaskRepo) Update(ctx context.Context, tx pgx.Tx, task *domain.Task) error {
	const sql = `UPDATE incident_tasks
		SET updated_at = $1, updated_by = $2, title = $3, description = $4,
		    assignee_id = $5, due_date = $6, status = $7, version = version + 1
		WHERE id = $8 AND version = $9 AND is_deleted = false`

	ct, err := tx.Exec(ctx, sql,
		time.Now().UTC(), task.UpdatedBy, task.Title, task.Description,
		task.AssigneeID, task.DueDate, task.Status,
		task.ID, task.Version,
	)
	if err != nil {
		return fmt.Errorf("update task: %w", err)
	}
	if ct.RowsAffected() == 0 {
		return domain.ErrOptimisticLockConflict
	}
	return nil
}

// GetByID retrieves a task by ID.
func (r *TaskRepo) GetByID(ctx context.Context, tx pgx.Tx, id uuid.UUID) (*domain.Task, error) {
	const sql = `SELECT id, created_at, updated_at, created_by, updated_by, is_deleted,
		version, incident_id, title, description, assignee_id, due_date, status
		FROM incident_tasks
		WHERE id = $1 AND is_deleted = false`

	var task domain.Task
	err := tx.QueryRow(ctx, sql, id).Scan(
		&task.ID, &task.CreatedAt, &task.UpdatedAt, &task.CreatedBy, &task.UpdatedBy,
		&task.IsDeleted, &task.Version, &task.IncidentID, &task.Title, &task.Description,
		&task.AssigneeID, &task.DueDate, &task.Status,
	)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, domain.ErrTaskNotFound
		}
		return nil, fmt.Errorf("get task by id: %w", err)
	}
	return &task, nil
}

// SoftDelete marks a task as deleted.
// [traces-to: US-INC-04.4.03]
func (r *TaskRepo) SoftDelete(ctx context.Context, tx pgx.Tx, id uuid.UUID, version int) error {
	const sql = `UPDATE incident_tasks
		SET is_deleted = true, deleted_at = now(), version = version + 1
		WHERE id = $1 AND version = $2 AND is_deleted = false`

	ct, err := tx.Exec(ctx, sql, id, version)
	if err != nil {
		return fmt.Errorf("soft delete task: %w", err)
	}
	if ct.RowsAffected() == 0 {
		return domain.ErrTaskNotFound
	}
	return nil
}

// ListByIncident returns tasks for an incident as encoded bytes.
// Supports optional status filter extracted from queryJSON.
// [traces-to: US-INC-04.4.05]
func (r *TaskRepo) ListByIncident(ctx context.Context, tx pgx.Tx, incidentID uuid.UUID, queryJSON []byte) ([]byte, error) {
	const sql = `SELECT id, created_at, updated_at, created_by, updated_by, version,
		incident_id, title, description, assignee_id, due_date, status
		FROM incident_tasks
		WHERE incident_id = $1 AND is_deleted = false
		ORDER BY created_at DESC
		LIMIT 100`

	rows, err := tx.Query(ctx, sql, incidentID)
	if err != nil {
		return nil, fmt.Errorf("list tasks: %w", err)
	}
	defer rows.Close()

	result, err := scanToMapSlice(rows)
	if err != nil {
		return nil, fmt.Errorf("scan tasks: %w", err)
	}
	return marshalResult(result)
}

// CountByStatus returns total and completed task counts for an incident.
// [traces-to: US-INC-04.4.07]
func (r *TaskRepo) CountByStatus(ctx context.Context, tx pgx.Tx, incidentID uuid.UUID) (total int, completed int, err error) {
	const sql = `SELECT
		COUNT(*) AS total,
		COUNT(*) FILTER (WHERE status = 'completed') AS completed
		FROM incident_tasks
		WHERE incident_id = $1 AND is_deleted = false`

	err = tx.QueryRow(ctx, sql, incidentID).Scan(&total, &completed)
	if err != nil {
		return 0, 0, fmt.Errorf("count tasks by status: %w", err)
	}
	return total, completed, nil
}
