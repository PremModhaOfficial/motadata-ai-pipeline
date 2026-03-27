// Package postgres implements holiday repository for incident-sla-service.
// [traces-to: US-INC-05.0.02]
// [traces-to: US-INC-05.0.05]
package postgres

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/motadata/platform/services/incident-sla/internal/domain"
)

// HolidayRepo implements ports.HolidayStorer.
type HolidayRepo struct{}

// NewHolidayRepo creates a new HolidayRepo.
func NewHolidayRepo() *HolidayRepo { return &HolidayRepo{} }

// Create inserts a new holiday.
func (r *HolidayRepo) Create(ctx context.Context, tx pgx.Tx, h *domain.Holiday) error {
	sql := `INSERT INTO holidays
		(id, created_at, updated_at, created_by, updated_by, version,
		 schedule_id, name, holiday_date, is_recurring)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)`
	_, err := tx.Exec(ctx, sql,
		h.ID, h.CreatedAt, h.UpdatedAt, h.CreatedBy, h.UpdatedBy, h.Version,
		h.ScheduleID, h.Name, h.HolidayDate, h.IsRecurring)
	if err != nil {
		return fmt.Errorf("insert holiday: %w", err)
	}
	return nil
}

// GetByID retrieves a holiday by ID.
func (r *HolidayRepo) GetByID(ctx context.Context, tx pgx.Tx, id uuid.UUID) (*domain.Holiday, error) {
	sql := `SELECT id, created_at, updated_at, created_by, updated_by, is_deleted, deleted_at,
		version, schedule_id, name, holiday_date, is_recurring
		FROM holidays WHERE id = $1 AND is_deleted = false`
	row := tx.QueryRow(ctx, sql, id)
	h := &domain.Holiday{}
	err := row.Scan(
		&h.ID, &h.CreatedAt, &h.UpdatedAt, &h.CreatedBy, &h.UpdatedBy,
		&h.IsDeleted, &h.DeletedAt, &h.Version, &h.ScheduleID,
		&h.Name, &h.HolidayDate, &h.IsRecurring)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, domain.ErrHolidayNotFound
		}
		return nil, fmt.Errorf("get holiday by id: %w", err)
	}
	return h, nil
}

// SoftDelete marks a holiday as deleted.
func (r *HolidayRepo) SoftDelete(ctx context.Context, tx pgx.Tx, id uuid.UUID, version int) error {
	sql := `UPDATE holidays
		SET is_deleted = true, deleted_at = now(), updated_at = now()
		WHERE id = $1 AND version = $2 AND is_deleted = false`
	tag, err := tx.Exec(ctx, sql, id, version)
	if err != nil {
		return fmt.Errorf("soft delete holiday: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return domain.ErrOptimisticLockConflict
	}
	return nil
}

// ListBySchedule returns holidays for a schedule as encoded bytes.
func (r *HolidayRepo) ListBySchedule(ctx context.Context, tx pgx.Tx, scheduleID uuid.UUID, queryJSON []byte) ([]byte, error) {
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
		schedule_id, name, holiday_date, is_recurring
		FROM holidays WHERE schedule_id = $1 AND is_deleted = false
		ORDER BY holiday_date ASC LIMIT $2 OFFSET $3`
	rows, err := tx.Query(ctx, sql, scheduleID, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("list holidays by schedule: %w", err)
	}
	defer rows.Close()

	var results []map[string]any
	for rows.Next() {
		h := &domain.Holiday{}
		if err := rows.Scan(&h.ID, &h.CreatedAt, &h.UpdatedAt, &h.CreatedBy,
			&h.UpdatedBy, &h.Version, &h.ScheduleID,
			&h.Name, &h.HolidayDate, &h.IsRecurring); err != nil {
			return nil, fmt.Errorf("scan holiday: %w", err)
		}
		results = append(results, map[string]any{
			"id": h.ID, "created_at": h.CreatedAt, "updated_at": h.UpdatedAt,
			"created_by": h.CreatedBy, "updated_by": h.UpdatedBy, "version": h.Version,
			"schedule_id": h.ScheduleID, "name": h.Name, "holiday_date": h.HolidayDate,
			"is_recurring": h.IsRecurring,
		})
	}
	if results == nil {
		results = []map[string]any{}
	}

	data, err := json.Marshal(results)
	if err != nil {
		return nil, fmt.Errorf("marshal holidays list: %w", err)
	}
	return data, nil
}

// ExistsByScheduleAndDate checks if a holiday exists for the given schedule and date.
func (r *HolidayRepo) ExistsByScheduleAndDate(ctx context.Context, tx pgx.Tx, scheduleID uuid.UUID, date string) (bool, error) {
	sql := `SELECT EXISTS(SELECT 1 FROM holidays WHERE schedule_id = $1 AND holiday_date::date = $2::date AND is_deleted = false)`
	var exists bool
	err := tx.QueryRow(ctx, sql, scheduleID, date).Scan(&exists)
	if err != nil {
		return false, fmt.Errorf("exists holiday by schedule and date: %w", err)
	}
	return exists, nil
}
