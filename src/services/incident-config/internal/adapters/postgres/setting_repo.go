// Package postgres implements category setting repository for incident-config-service.
// [traces-to: scaffold]
// [traces-to: US-INC-02.2.04]
package postgres

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/motadata/platform/services/incident-config/internal/domain"
)

// CategorySettingRepo implements ports.CategorySettingStorer.
type CategorySettingRepo struct{}

// NewCategorySettingRepo creates a new CategorySettingRepo.
func NewCategorySettingRepo() *CategorySettingRepo { return &CategorySettingRepo{} }

// Get retrieves the singleton category setting. Returns ErrSettingNotFound if none exists.
func (r *CategorySettingRepo) Get(ctx context.Context, tx pgx.Tx) (*domain.CategorySetting, error) {
	const sql = `SELECT id, created_at, updated_at, created_by, updated_by,
		is_deleted, deleted_at, version, category_required, require_leaf_only
	FROM category_settings WHERE is_deleted = false
	ORDER BY created_at ASC LIMIT 1`

	s := &domain.CategorySetting{}
	err := tx.QueryRow(ctx, sql).Scan(
		&s.ID, &s.CreatedAt, &s.UpdatedAt, &s.CreatedBy, &s.UpdatedBy,
		&s.IsDeleted, &s.DeletedAt, &s.Version, &s.CategoryRequired, &s.RequireLeafOnly,
	)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, domain.ErrSettingNotFound
		}
		return nil, fmt.Errorf("get category setting: %w", err)
	}
	return s, nil
}

// Upsert inserts or updates the category setting using INSERT ON CONFLICT pattern.
// Since there is no unique constraint suitable for ON CONFLICT, we use a
// "get-or-insert then update" approach within the same transaction.
func (r *CategorySettingRepo) Upsert(ctx context.Context, tx pgx.Tx, setting *domain.CategorySetting) error {
	// Try to get existing row.
	existing, err := r.Get(ctx, tx)
	if err != nil && err != domain.ErrSettingNotFound {
		return fmt.Errorf("upsert check existing: %w", err)
	}

	if existing == nil {
		// Insert new singleton.
		const insertSQL = `INSERT INTO category_settings (
			id, created_at, updated_at, created_by, updated_by,
			is_deleted, version, category_required, require_leaf_only
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)`

		_, err := tx.Exec(ctx, insertSQL,
			setting.ID, setting.CreatedAt, setting.UpdatedAt, setting.CreatedBy, setting.UpdatedBy,
			setting.IsDeleted, setting.Version, setting.CategoryRequired, setting.RequireLeafOnly,
		)
		if err != nil {
			return fmt.Errorf("insert category setting: %w", err)
		}
		return nil
	}

	// Update existing singleton with optimistic locking.
	const updateSQL = `UPDATE category_settings SET
		updated_at = $1, updated_by = $2, category_required = $3,
		require_leaf_only = $4, version = version + 1
	WHERE id = $5 AND version = $6 AND is_deleted = false`

	tag, err := tx.Exec(ctx, updateSQL,
		setting.UpdatedAt, setting.UpdatedBy, setting.CategoryRequired,
		setting.RequireLeafOnly,
		existing.ID, existing.Version,
	)
	if err != nil {
		return fmt.Errorf("update category setting: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return domain.ErrOptimisticLockConflict
	}
	return nil
}
