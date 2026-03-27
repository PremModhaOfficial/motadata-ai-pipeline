// Package postgres implements worklog repository for incident-collab-service.
// [traces-to: US-INC-04.2.01]
// [traces-to: US-INC-04.2.02]
// [traces-to: US-INC-04.2.03]
// [traces-to: US-INC-04.2.04]
// [traces-to: US-INC-04.2.05]
// [traces-to: US-INC-04.2.06]
package postgres

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/motadata/platform/services/incident-collab/internal/domain"
)

// WorklogRepo implements ports.WorklogStorer.
type WorklogRepo struct{}

// NewWorklogRepo creates a new WorklogRepo.
func NewWorklogRepo() *WorklogRepo { return &WorklogRepo{} }

// Create inserts a new worklog entry.
func (r *WorklogRepo) Create(ctx context.Context, tx pgx.Tx, entry *domain.WorklogEntry) error {
	const sql = `INSERT INTO worklog_entries
		(id, created_at, updated_at, created_by, updated_by, is_deleted, version,
		 incident_id, agent_id, logged_date, time_spent_seconds, description)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)`

	_, err := tx.Exec(ctx, sql,
		entry.ID, entry.CreatedAt, entry.UpdatedAt, entry.CreatedBy, entry.UpdatedBy,
		entry.IsDeleted, entry.Version,
		entry.IncidentID, entry.AgentID, entry.LoggedDate, entry.TimeSpentSeconds,
		entry.Description,
	)
	if err != nil {
		return fmt.Errorf("insert worklog entry: %w", err)
	}
	return nil
}

// GetByID retrieves a worklog entry by ID.
// [traces-to: US-INC-04.2.02]
func (r *WorklogRepo) GetByID(ctx context.Context, tx pgx.Tx, id uuid.UUID) (*domain.WorklogEntry, error) {
	const sql = `SELECT id, created_at, updated_at, created_by, updated_by, is_deleted,
		version, incident_id, agent_id, logged_date, time_spent_seconds, description
		FROM worklog_entries
		WHERE id = $1 AND is_deleted = false`

	var entry domain.WorklogEntry
	err := tx.QueryRow(ctx, sql, id).Scan(
		&entry.ID, &entry.CreatedAt, &entry.UpdatedAt, &entry.CreatedBy, &entry.UpdatedBy,
		&entry.IsDeleted, &entry.Version, &entry.IncidentID, &entry.AgentID,
		&entry.LoggedDate, &entry.TimeSpentSeconds, &entry.Description,
	)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, domain.ErrWorklogNotFound
		}
		return nil, fmt.Errorf("get worklog entry by id: %w", err)
	}
	return &entry, nil
}

// Update modifies a worklog entry with optimistic locking.
func (r *WorklogRepo) Update(ctx context.Context, tx pgx.Tx, entry *domain.WorklogEntry) error {
	const sql = `UPDATE worklog_entries
		SET updated_at = $1, updated_by = $2, logged_date = $3,
		    time_spent_seconds = $4, description = $5, version = version + 1
		WHERE id = $6 AND version = $7 AND is_deleted = false`

	ct, err := tx.Exec(ctx, sql,
		time.Now().UTC(), entry.UpdatedBy, entry.LoggedDate,
		entry.TimeSpentSeconds, entry.Description,
		entry.ID, entry.Version,
	)
	if err != nil {
		return fmt.Errorf("update worklog entry: %w", err)
	}
	if ct.RowsAffected() == 0 {
		return domain.ErrOptimisticLockConflict
	}
	return nil
}

// SoftDelete marks a worklog entry as deleted.
func (r *WorklogRepo) SoftDelete(ctx context.Context, tx pgx.Tx, id uuid.UUID, version int) error {
	const sql = `UPDATE worklog_entries
		SET is_deleted = true, deleted_at = now(), version = version + 1
		WHERE id = $1 AND version = $2 AND is_deleted = false`

	ct, err := tx.Exec(ctx, sql, id, version)
	if err != nil {
		return fmt.Errorf("soft delete worklog entry: %w", err)
	}
	if ct.RowsAffected() == 0 {
		return domain.ErrWorklogNotFound
	}
	return nil
}

// ListByIncident returns worklog entries for an incident as encoded bytes.
// [traces-to: US-INC-04.2.04]
func (r *WorklogRepo) ListByIncident(ctx context.Context, tx pgx.Tx, incidentID uuid.UUID, queryJSON []byte) ([]byte, error) {
	const sql = `SELECT id, created_at, updated_at, created_by, updated_by, version,
		incident_id, agent_id, logged_date, time_spent_seconds, description
		FROM worklog_entries
		WHERE incident_id = $1 AND is_deleted = false
		ORDER BY created_at DESC
		LIMIT 100`

	rows, err := tx.Query(ctx, sql, incidentID)
	if err != nil {
		return nil, fmt.Errorf("list worklog entries: %w", err)
	}
	defer rows.Close()

	result, err := scanToMapSlice(rows)
	if err != nil {
		return nil, fmt.Errorf("scan worklog entries: %w", err)
	}
	return marshalResult(result)
}

// SumTimeSpent returns the total time spent in seconds for an incident.
// [traces-to: US-INC-04.2.05]
func (r *WorklogRepo) SumTimeSpent(ctx context.Context, tx pgx.Tx, incidentID uuid.UUID) (int64, error) {
	const sql = `SELECT COALESCE(SUM(time_spent_seconds), 0)
		FROM worklog_entries
		WHERE incident_id = $1 AND is_deleted = false`

	var total int64
	err := tx.QueryRow(ctx, sql, incidentID).Scan(&total)
	if err != nil {
		return 0, fmt.Errorf("sum time spent: %w", err)
	}
	return total, nil
}

// SumByDateRange returns the total time spent in seconds within a date range.
// [traces-to: US-INC-04.2.06]
func (r *WorklogRepo) SumByDateRange(ctx context.Context, tx pgx.Tx, incidentID uuid.UUID, from, to time.Time) (int64, error) {
	const sql = `SELECT COALESCE(SUM(time_spent_seconds), 0)
		FROM worklog_entries
		WHERE incident_id = $1 AND is_deleted = false
		AND logged_date >= $2 AND logged_date <= $3`

	var total int64
	err := tx.QueryRow(ctx, sql, incidentID, from, to).Scan(&total)
	if err != nil {
		return 0, fmt.Errorf("sum time spent by date range: %w", err)
	}
	return total, nil
}
