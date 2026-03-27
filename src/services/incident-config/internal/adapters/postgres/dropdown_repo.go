// Package postgres implements dropdown option repository for incident-config-service.
// [traces-to: scaffold]
// [traces-to: US-INC-03.1.01]
// [traces-to: US-INC-03.2.04]
package postgres

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/motadata/platform/services/incident-config/internal/domain"
)

// DropdownOptionRepo implements ports.DropdownOptionStorer.
type DropdownOptionRepo struct{}

// NewDropdownOptionRepo creates a new DropdownOptionRepo.
func NewDropdownOptionRepo() *DropdownOptionRepo { return &DropdownOptionRepo{} }

// Create inserts a new dropdown option.
func (r *DropdownOptionRepo) Create(ctx context.Context, tx pgx.Tx, opt *domain.DropdownOption) error {
	const sql = `INSERT INTO dropdown_options (
		id, created_at, updated_at, created_by, updated_by,
		is_deleted, version, field_id, value, label,
		sort_order, is_default
	) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)`

	_, err := tx.Exec(ctx, sql,
		opt.ID, opt.CreatedAt, opt.UpdatedAt, opt.CreatedBy, opt.UpdatedBy,
		opt.IsDeleted, opt.Version, opt.FieldID, opt.Value, opt.Label,
		opt.SortOrder, opt.IsDefault,
	)
	if err != nil {
		return fmt.Errorf("insert dropdown option: %w", err)
	}
	return nil
}

// Update modifies a dropdown option with optimistic locking.
func (r *DropdownOptionRepo) Update(ctx context.Context, tx pgx.Tx, opt *domain.DropdownOption) error {
	const sql = `UPDATE dropdown_options SET
		updated_at = $1, updated_by = $2, value = $3, label = $4,
		sort_order = $5, is_default = $6, version = version + 1
	WHERE id = $7 AND version = $8 AND is_deleted = false`

	tag, err := tx.Exec(ctx, sql,
		opt.UpdatedAt, opt.UpdatedBy, opt.Value, opt.Label,
		opt.SortOrder, opt.IsDefault,
		opt.ID, opt.Version,
	)
	if err != nil {
		return fmt.Errorf("update dropdown option: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return domain.ErrOptimisticLockConflict
	}
	return nil
}

// SoftDelete marks a dropdown option as deleted.
func (r *DropdownOptionRepo) SoftDelete(ctx context.Context, tx pgx.Tx, id uuid.UUID, version int) error {
	const sql = `UPDATE dropdown_options SET is_deleted = true, deleted_at = now(), version = version + 1
	WHERE id = $1 AND version = $2 AND is_deleted = false`

	tag, err := tx.Exec(ctx, sql, id, version)
	if err != nil {
		return fmt.Errorf("soft delete dropdown option: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return domain.ErrOptimisticLockConflict
	}
	return nil
}

// ListByField returns dropdown options for a field as JSON-encoded paginated result.
func (r *DropdownOptionRepo) ListByField(ctx context.Context, tx pgx.Tx, fieldID uuid.UUID, queryJSON []byte) ([]byte, error) {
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

	countSQL := `SELECT count(*) FROM dropdown_options WHERE field_id = $1 AND is_deleted = false`
	var total int
	if err := tx.QueryRow(ctx, countSQL, fieldID).Scan(&total); err != nil {
		return nil, fmt.Errorf("count dropdown options: %w", err)
	}

	const sql = `SELECT id, created_at, updated_at, created_by, updated_by,
		is_deleted, deleted_at, version, field_id, value, label,
		sort_order, is_default
	FROM dropdown_options
	WHERE field_id = $1 AND is_deleted = false
	ORDER BY sort_order ASC, value ASC
	LIMIT $2 OFFSET $3`

	rows, err := tx.Query(ctx, sql, fieldID, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("list dropdown options: %w", err)
	}
	defer rows.Close()

	var opts []*domain.DropdownOption
	for rows.Next() {
		o := &domain.DropdownOption{}
		if err := rows.Scan(
			&o.ID, &o.CreatedAt, &o.UpdatedAt, &o.CreatedBy, &o.UpdatedBy,
			&o.IsDeleted, &o.DeletedAt, &o.Version, &o.FieldID, &o.Value, &o.Label,
			&o.SortOrder, &o.IsDefault,
		); err != nil {
			return nil, fmt.Errorf("scan dropdown option row: %w", err)
		}
		opts = append(opts, o)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate dropdown option rows: %w", err)
	}

	result := struct {
		Items  []*domain.DropdownOption `json:"items"`
		Total  int                      `json:"total"`
		Limit  int                      `json:"limit"`
		Offset int                      `json:"offset"`
	}{
		Items:  opts,
		Total:  total,
		Limit:  limit,
		Offset: offset,
	}
	if result.Items == nil {
		result.Items = []*domain.DropdownOption{}
	}

	return json.Marshal(result)
}
