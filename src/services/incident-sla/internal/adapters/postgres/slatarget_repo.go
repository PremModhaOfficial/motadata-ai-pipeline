// Package postgres implements SLA target repository for incident-sla-service.
// [traces-to: US-INC-05.0.03]
package postgres

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/motadata/platform/services/incident-sla/internal/domain"
)

// SLATargetRepo implements ports.SLATargetStorer.
type SLATargetRepo struct{}

// NewSLATargetRepo creates a new SLATargetRepo.
func NewSLATargetRepo() *SLATargetRepo { return &SLATargetRepo{} }

// Create inserts a new SLA target config.
func (r *SLATargetRepo) Create(ctx context.Context, tx pgx.Tx, target *domain.SLATarget) error {
	sql := `INSERT INTO sla_targets
		(id, created_at, updated_at, created_by, updated_by, version,
		 priority, sla_type, target_seconds, schedule_id, is_active)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)`
	_, err := tx.Exec(ctx, sql,
		target.ID, target.CreatedAt, target.UpdatedAt, target.CreatedBy, target.UpdatedBy,
		target.Version, target.Priority, target.SLAType, target.TargetSeconds,
		target.ScheduleID, target.IsActive)
	if err != nil {
		return fmt.Errorf("insert sla_targets: %w", err)
	}
	return nil
}

// GetByID retrieves an SLA target by ID.
func (r *SLATargetRepo) GetByID(ctx context.Context, tx pgx.Tx, id uuid.UUID) (*domain.SLATarget, error) {
	sql := `SELECT id, created_at, updated_at, created_by, updated_by, is_deleted, deleted_at,
		version, priority, sla_type, target_seconds, schedule_id, is_active
		FROM sla_targets WHERE id = $1 AND is_deleted = false`
	row := tx.QueryRow(ctx, sql, id)
	t := &domain.SLATarget{}
	err := row.Scan(
		&t.ID, &t.CreatedAt, &t.UpdatedAt, &t.CreatedBy, &t.UpdatedBy,
		&t.IsDeleted, &t.DeletedAt, &t.Version, &t.Priority, &t.SLAType,
		&t.TargetSeconds, &t.ScheduleID, &t.IsActive)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, domain.ErrSLATargetNotFound
		}
		return nil, fmt.Errorf("get sla_targets by id: %w", err)
	}
	return t, nil
}

// Update modifies an SLA target with optimistic locking.
func (r *SLATargetRepo) Update(ctx context.Context, tx pgx.Tx, target *domain.SLATarget) error {
	sql := `UPDATE sla_targets
		SET updated_at = $1, updated_by = $2, version = version + 1,
		    priority = $3, sla_type = $4, target_seconds = $5, schedule_id = $6, is_active = $7
		WHERE id = $8 AND version = $9 AND is_deleted = false`
	tag, err := tx.Exec(ctx, sql,
		target.UpdatedAt, target.UpdatedBy, target.Priority, target.SLAType,
		target.TargetSeconds, target.ScheduleID, target.IsActive,
		target.ID, target.Version)
	if err != nil {
		return fmt.Errorf("update sla_targets: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return domain.ErrOptimisticLockConflict
	}
	return nil
}

// List returns SLA targets as encoded bytes.
func (r *SLATargetRepo) List(ctx context.Context, tx pgx.Tx, queryJSON []byte) ([]byte, error) {
	limit := 100
	offset := 0

	if len(queryJSON) > 0 {
		var q struct {
			Limit  *int `json:"limit"`
			Offset *int `json:"offset"`
		}
		if err := json.Unmarshal(queryJSON, &q); err == nil {
			if q.Limit != nil && *q.Limit > 0 && *q.Limit <= 1000 {
				limit = *q.Limit
			}
			if q.Offset != nil && *q.Offset >= 0 {
				offset = *q.Offset
			}
		}
	}

	sql := `SELECT id, created_at, updated_at, created_by, updated_by, version,
		priority, sla_type, target_seconds, schedule_id, is_active
		FROM sla_targets WHERE is_deleted = false
		ORDER BY created_at DESC LIMIT $1 OFFSET $2`
	rows, err := tx.Query(ctx, sql, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("list sla_targets: %w", err)
	}
	defer rows.Close()

	var results []map[string]any
	for rows.Next() {
		t := &domain.SLATarget{}
		if err := rows.Scan(&t.ID, &t.CreatedAt, &t.UpdatedAt, &t.CreatedBy,
			&t.UpdatedBy, &t.Version, &t.Priority, &t.SLAType,
			&t.TargetSeconds, &t.ScheduleID, &t.IsActive); err != nil {
			return nil, fmt.Errorf("scan sla_targets: %w", err)
		}
		results = append(results, map[string]any{
			"id": t.ID, "created_at": t.CreatedAt, "updated_at": t.UpdatedAt,
			"created_by": t.CreatedBy, "updated_by": t.UpdatedBy, "version": t.Version,
			"priority": t.Priority, "sla_type": t.SLAType,
			"target_seconds": t.TargetSeconds, "schedule_id": t.ScheduleID,
			"is_active": t.IsActive,
		})
	}
	if results == nil {
		results = []map[string]any{}
	}

	data, err := json.Marshal(results)
	if err != nil {
		return nil, fmt.Errorf("marshal sla_targets list: %w", err)
	}
	return data, nil
}

// GetByPriorityAndType retrieves an active SLA target by priority and type.
func (r *SLATargetRepo) GetByPriorityAndType(ctx context.Context, tx pgx.Tx, priority, slaType string) (*domain.SLATarget, error) {
	sql := `SELECT id, created_at, updated_at, created_by, updated_by, is_deleted, deleted_at,
		version, priority, sla_type, target_seconds, schedule_id, is_active
		FROM sla_targets WHERE priority = $1 AND sla_type = $2 AND is_active = true AND is_deleted = false`
	row := tx.QueryRow(ctx, sql, priority, slaType)
	t := &domain.SLATarget{}
	err := row.Scan(
		&t.ID, &t.CreatedAt, &t.UpdatedAt, &t.CreatedBy, &t.UpdatedBy,
		&t.IsDeleted, &t.DeletedAt, &t.Version, &t.Priority, &t.SLAType,
		&t.TargetSeconds, &t.ScheduleID, &t.IsActive)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, domain.ErrSLATargetNotFound
		}
		return nil, fmt.Errorf("get sla_target by priority+type: %w", err)
	}
	return t, nil
}
