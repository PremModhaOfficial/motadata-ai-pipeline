// Package postgres implements filter preset repository for incident-core-service.
// [traces-to: US-INC-01.3.08]
package postgres

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/motadata/platform/services/incident-core/internal/domain"
)

// FilterPresetRepo implements ports.FilterPresetStorer using PostgreSQL.
type FilterPresetRepo struct{}

// NewFilterPresetRepo creates a new FilterPresetRepo.
func NewFilterPresetRepo() *FilterPresetRepo {
	return &FilterPresetRepo{}
}

// Create inserts a new filter preset.
// [traces-to: US-INC-01.3.08]
func (r *FilterPresetRepo) Create(ctx context.Context, tx pgx.Tx, preset *domain.SavedFilterPreset) error {
	_, err := tx.Exec(ctx, `
		INSERT INTO saved_filter_presets (
			id, created_at, updated_at, created_by, updated_by,
			is_deleted, version, owner_id, name, filter_config,
			is_default, view_type
		) VALUES (
			$1, $2, $3, $4, $5,
			$6, $7, $8, $9, $10,
			$11, $12
		)`,
		preset.ID, preset.CreatedAt, preset.UpdatedAt, preset.CreatedBy, preset.UpdatedBy,
		preset.IsDeleted, preset.Version, preset.OwnerID, preset.Name, preset.FilterConfig,
		preset.IsDefault, preset.ViewType,
	)
	if err != nil {
		return fmt.Errorf("preset repo create: %w", err)
	}
	return nil
}

// SoftDelete marks a preset as deleted.
// [traces-to: US-INC-01.3.08]
func (r *FilterPresetRepo) SoftDelete(ctx context.Context, tx pgx.Tx, id uuid.UUID, version int) error {
	ct, err := tx.Exec(ctx, `
		UPDATE saved_filter_presets SET is_deleted = true, deleted_at = now(), updated_at = now()
		WHERE id = $1 AND version = $2 AND is_deleted = false`, id, version)
	if err != nil {
		return fmt.Errorf("preset repo soft delete: %w", err)
	}
	if ct.RowsAffected() == 0 {
		return domain.ErrPresetNotFound
	}
	return nil
}

// ListByOwner returns presets for an owner as JSON bytes.
// [traces-to: US-INC-01.3.08]
func (r *FilterPresetRepo) ListByOwner(ctx context.Context, tx pgx.Tx, ownerID uuid.UUID, queryJSON []byte) ([]byte, error) {
	limit, offset := parsePagination(queryJSON)

	rows, err := tx.Query(ctx, `
		SELECT id, created_at, updated_at, created_by, updated_by,
			is_deleted, deleted_at, version, owner_id, name, filter_config,
			is_default, view_type
		FROM saved_filter_presets
		WHERE owner_id = $1 AND is_deleted = false
		ORDER BY created_at DESC
		LIMIT $2 OFFSET $3`,
		ownerID, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("preset repo list by owner: %w", err)
	}
	defer rows.Close()

	var presets []*domain.SavedFilterPreset
	for rows.Next() {
		p := &domain.SavedFilterPreset{}
		if err := rows.Scan(
			&p.ID, &p.CreatedAt, &p.UpdatedAt, &p.CreatedBy, &p.UpdatedBy,
			&p.IsDeleted, &p.DeletedAt, &p.Version, &p.OwnerID, &p.Name, &p.FilterConfig,
			&p.IsDefault, &p.ViewType,
		); err != nil {
			return nil, fmt.Errorf("preset repo scan: %w", err)
		}
		presets = append(presets, p)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("preset repo rows: %w", err)
	}

	data, err := json.Marshal(presets)
	if err != nil {
		return nil, fmt.Errorf("preset repo marshal: %w", err)
	}
	return data, nil
}
