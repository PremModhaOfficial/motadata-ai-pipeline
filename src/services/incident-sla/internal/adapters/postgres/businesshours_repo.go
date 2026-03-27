// Package postgres implements repository adapters for incident-sla-service.
// [traces-to: US-INC-05.0.01]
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

// BusinessHoursRepo implements ports.BusinessHoursStorer.
type BusinessHoursRepo struct{}

// NewBusinessHoursRepo creates a new BusinessHoursRepo.
func NewBusinessHoursRepo() *BusinessHoursRepo { return &BusinessHoursRepo{} }

// Create inserts a new business hours schedule.
func (r *BusinessHoursRepo) Create(ctx context.Context, tx pgx.Tx, bh *domain.BusinessHours) error {
	sql := `INSERT INTO business_hours_schedules
		(id, created_at, updated_at, created_by, updated_by, version,
		 name, description, timezone, working_hours, is_default)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)`
	_, err := tx.Exec(ctx, sql,
		bh.ID, bh.CreatedAt, bh.UpdatedAt, bh.CreatedBy, bh.UpdatedBy, bh.Version,
		bh.Name, bh.Description, bh.Timezone, bh.WorkingHours, bh.IsDefault)
	if err != nil {
		return fmt.Errorf("insert business_hours_schedules: %w", err)
	}
	return nil
}

// GetByID retrieves a schedule by ID.
func (r *BusinessHoursRepo) GetByID(ctx context.Context, tx pgx.Tx, id uuid.UUID) (*domain.BusinessHours, error) {
	sql := `SELECT id, created_at, updated_at, created_by, updated_by, is_deleted, deleted_at,
		version, name, description, timezone, working_hours, is_default
		FROM business_hours_schedules WHERE id = $1 AND is_deleted = false`
	row := tx.QueryRow(ctx, sql, id)
	bh := &domain.BusinessHours{}
	err := row.Scan(
		&bh.ID, &bh.CreatedAt, &bh.UpdatedAt, &bh.CreatedBy, &bh.UpdatedBy,
		&bh.IsDeleted, &bh.DeletedAt, &bh.Version, &bh.Name, &bh.Description,
		&bh.Timezone, &bh.WorkingHours, &bh.IsDefault)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, domain.ErrBusinessHoursNotFound
		}
		return nil, fmt.Errorf("get business_hours_schedules by id: %w", err)
	}
	return bh, nil
}

// Update modifies a schedule with optimistic locking.
func (r *BusinessHoursRepo) Update(ctx context.Context, tx pgx.Tx, bh *domain.BusinessHours) error {
	sql := `UPDATE business_hours_schedules
		SET updated_at = $1, updated_by = $2, version = version + 1,
		    name = $3, description = $4, timezone = $5, working_hours = $6, is_default = $7
		WHERE id = $8 AND version = $9 AND is_deleted = false`
	tag, err := tx.Exec(ctx, sql,
		bh.UpdatedAt, bh.UpdatedBy, bh.Name, bh.Description,
		bh.Timezone, bh.WorkingHours, bh.IsDefault,
		bh.ID, bh.Version)
	if err != nil {
		return fmt.Errorf("update business_hours_schedules: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return domain.ErrOptimisticLockConflict
	}
	return nil
}

// SoftDelete marks a schedule as deleted.
func (r *BusinessHoursRepo) SoftDelete(ctx context.Context, tx pgx.Tx, id uuid.UUID, version int) error {
	sql := `UPDATE business_hours_schedules
		SET is_deleted = true, deleted_at = now(), updated_at = now()
		WHERE id = $1 AND version = $2 AND is_deleted = false`
	tag, err := tx.Exec(ctx, sql, id, version)
	if err != nil {
		return fmt.Errorf("soft delete business_hours_schedules: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return domain.ErrOptimisticLockConflict
	}
	return nil
}

// ClearDefault sets is_default=false on all schedules (used before setting a new default).
func (r *BusinessHoursRepo) ClearDefault(ctx context.Context, tx pgx.Tx) error {
	sql := `UPDATE business_hours_schedules SET is_default = false WHERE is_default = true AND is_deleted = false`
	_, err := tx.Exec(ctx, sql)
	if err != nil {
		return fmt.Errorf("clear default business_hours_schedules: %w", err)
	}
	return nil
}

// List returns schedules as JSON-encoded bytes with pagination.
func (r *BusinessHoursRepo) List(ctx context.Context, tx pgx.Tx, queryJSON []byte) ([]byte, error) {
	// Default pagination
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
		name, description, timezone, working_hours, is_default
		FROM business_hours_schedules WHERE is_deleted = false
		ORDER BY created_at DESC LIMIT $1 OFFSET $2`
	rows, err := tx.Query(ctx, sql, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("list business_hours_schedules: %w", err)
	}
	defer rows.Close()

	var results []map[string]any
	for rows.Next() {
		bh := &domain.BusinessHours{}
		if err := rows.Scan(&bh.ID, &bh.CreatedAt, &bh.UpdatedAt, &bh.CreatedBy,
			&bh.UpdatedBy, &bh.Version, &bh.Name, &bh.Description,
			&bh.Timezone, &bh.WorkingHours, &bh.IsDefault); err != nil {
			return nil, fmt.Errorf("scan business_hours_schedules: %w", err)
		}
		results = append(results, map[string]any{
			"id": bh.ID, "created_at": bh.CreatedAt, "updated_at": bh.UpdatedAt,
			"created_by": bh.CreatedBy, "updated_by": bh.UpdatedBy, "version": bh.Version,
			"name": bh.Name, "description": bh.Description, "timezone": bh.Timezone,
			"working_hours": bh.WorkingHours, "is_default": bh.IsDefault,
		})
	}
	if results == nil {
		results = []map[string]any{}
	}

	data, err := json.Marshal(results)
	if err != nil {
		return nil, fmt.Errorf("marshal business_hours list: %w", err)
	}
	return data, nil
}
