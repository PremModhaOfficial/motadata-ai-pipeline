// Package postgres implements repository adapters for incident-config-service.
// [traces-to: scaffold]
// [traces-to: US-INC-02.1.01]
// [traces-to: US-INC-02.1.02]
// [traces-to: US-INC-02.1.03]
// [traces-to: US-INC-02.1.04]
// [traces-to: US-INC-02.1.05]
// [traces-to: US-INC-02.1.06]
package postgres

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/motadata/platform/services/incident-config/internal/domain"
)

// CategoryRepo implements ports.CategoryStorer.
type CategoryRepo struct{}

// NewCategoryRepo creates a new CategoryRepo.
func NewCategoryRepo() *CategoryRepo { return &CategoryRepo{} }

// Create inserts a new category.
func (r *CategoryRepo) Create(ctx context.Context, tx pgx.Tx, cat *domain.Category) error {
	const sql = `INSERT INTO categories (
		id, created_at, updated_at, created_by, updated_by,
		is_deleted, version, name, description, parent_id,
		path, depth, is_selectable, is_archived, sort_order
	) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15)`

	_, err := tx.Exec(ctx, sql,
		cat.ID, cat.CreatedAt, cat.UpdatedAt, cat.CreatedBy, cat.UpdatedBy,
		cat.IsDeleted, cat.Version, cat.Name, cat.Description, cat.ParentID,
		cat.Path, cat.Depth, cat.IsSelectable, cat.IsArchived, cat.SortOrder,
	)
	if err != nil {
		return fmt.Errorf("insert category: %w", err)
	}
	return nil
}

// GetByID retrieves a category by ID.
func (r *CategoryRepo) GetByID(ctx context.Context, tx pgx.Tx, id uuid.UUID) (*domain.Category, error) {
	const sql = `SELECT id, created_at, updated_at, created_by, updated_by,
		is_deleted, deleted_at, version, name, description, parent_id,
		path, depth, is_selectable, is_archived, archived_at, sort_order
	FROM categories WHERE id = $1 AND is_deleted = false`

	cat := &domain.Category{}
	err := tx.QueryRow(ctx, sql, id).Scan(
		&cat.ID, &cat.CreatedAt, &cat.UpdatedAt, &cat.CreatedBy, &cat.UpdatedBy,
		&cat.IsDeleted, &cat.DeletedAt, &cat.Version, &cat.Name, &cat.Description,
		&cat.ParentID, &cat.Path, &cat.Depth, &cat.IsSelectable, &cat.IsArchived,
		&cat.ArchivedAt, &cat.SortOrder,
	)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, domain.ErrCategoryNotFound
		}
		return nil, fmt.Errorf("get category by id: %w", err)
	}
	return cat, nil
}

// ExistsByNameAndParent checks if a category with the given name exists under the given parent.
func (r *CategoryRepo) ExistsByNameAndParent(ctx context.Context, tx pgx.Tx, name string, parentID *uuid.UUID) (bool, error) {
	var sql string
	var args []any

	if parentID == nil {
		sql = `SELECT EXISTS(SELECT 1 FROM categories WHERE name = $1 AND parent_id IS NULL AND is_deleted = false)`
		args = []any{name}
	} else {
		sql = `SELECT EXISTS(SELECT 1 FROM categories WHERE name = $1 AND parent_id = $2 AND is_deleted = false)`
		args = []any{name, *parentID}
	}

	var exists bool
	if err := tx.QueryRow(ctx, sql, args...).Scan(&exists); err != nil {
		return false, fmt.Errorf("check category name uniqueness: %w", err)
	}
	return exists, nil
}

// Update modifies a category with optimistic locking.
// [traces-to: US-INC-02.1.02]
func (r *CategoryRepo) Update(ctx context.Context, tx pgx.Tx, cat *domain.Category) error {
	const sql = `UPDATE categories SET
		updated_at = $1, updated_by = $2, name = $3, description = $4,
		is_selectable = $5, sort_order = $6, version = version + 1
	WHERE id = $7 AND version = $8 AND is_deleted = false`

	tag, err := tx.Exec(ctx, sql,
		cat.UpdatedAt, cat.UpdatedBy, cat.Name, cat.Description,
		cat.IsSelectable, cat.SortOrder,
		cat.ID, cat.Version,
	)
	if err != nil {
		return fmt.Errorf("update category: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return domain.ErrOptimisticLockConflict
	}
	return nil
}

// SoftDelete marks a category as deleted.
func (r *CategoryRepo) SoftDelete(ctx context.Context, tx pgx.Tx, id uuid.UUID, version int) error {
	const sql = `UPDATE categories SET is_deleted = true, deleted_at = now(), version = version + 1
	WHERE id = $1 AND version = $2 AND is_deleted = false`

	tag, err := tx.Exec(ctx, sql, id, version)
	if err != nil {
		return fmt.Errorf("soft delete category: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return domain.ErrOptimisticLockConflict
	}
	return nil
}

// ListAll returns all active (non-deleted, non-archived) categories.
// [traces-to: US-INC-02.1.05]
func (r *CategoryRepo) ListAll(ctx context.Context, tx pgx.Tx) ([]*domain.Category, error) {
	const sql = `SELECT id, created_at, updated_at, created_by, updated_by,
		is_deleted, deleted_at, version, name, description, parent_id,
		path, depth, is_selectable, is_archived, archived_at, sort_order
	FROM categories WHERE is_deleted = false
	ORDER BY sort_order ASC, name ASC
	LIMIT 1000`

	rows, err := tx.Query(ctx, sql)
	if err != nil {
		return nil, fmt.Errorf("list all categories: %w", err)
	}
	defer rows.Close()

	return scanCategories(rows)
}

// ListChildren returns direct children of a given parent.
// [traces-to: US-INC-02.1.03]
func (r *CategoryRepo) ListChildren(ctx context.Context, tx pgx.Tx, parentID uuid.UUID) ([]*domain.Category, error) {
	const sql = `SELECT id, created_at, updated_at, created_by, updated_by,
		is_deleted, deleted_at, version, name, description, parent_id,
		path, depth, is_selectable, is_archived, archived_at, sort_order
	FROM categories WHERE parent_id = $1 AND is_deleted = false
	ORDER BY sort_order ASC, name ASC
	LIMIT 1000`

	rows, err := tx.Query(ctx, sql, parentID)
	if err != nil {
		return nil, fmt.Errorf("list children: %w", err)
	}
	defer rows.Close()

	return scanCategories(rows)
}

// ListDescendants returns all descendants whose path starts with the given prefix.
// [traces-to: US-INC-02.1.04]
func (r *CategoryRepo) ListDescendants(ctx context.Context, tx pgx.Tx, pathPrefix string) ([]*domain.Category, error) {
	const sql = `SELECT id, created_at, updated_at, created_by, updated_by,
		is_deleted, deleted_at, version, name, description, parent_id,
		path, depth, is_selectable, is_archived, archived_at, sort_order
	FROM categories WHERE path LIKE $1 AND is_deleted = false
	ORDER BY depth ASC, sort_order ASC
	LIMIT 1000`

	rows, err := tx.Query(ctx, sql, pathPrefix+"%")
	if err != nil {
		return nil, fmt.Errorf("list descendants: %w", err)
	}
	defer rows.Close()

	return scanCategories(rows)
}

// UpdatePath updates the path, depth, and parent_id of a category.
// [traces-to: US-INC-02.1.04]
func (r *CategoryRepo) UpdatePath(ctx context.Context, tx pgx.Tx, id uuid.UUID, newPath string, newDepth int, newParentID *uuid.UUID) error {
	const sql = `UPDATE categories SET
		path = $1, depth = $2, parent_id = $3, updated_at = now(), version = version + 1
	WHERE id = $4 AND is_deleted = false`

	_, err := tx.Exec(ctx, sql, newPath, newDepth, newParentID, id)
	if err != nil {
		return fmt.Errorf("update category path: %w", err)
	}
	return nil
}

// SetArchived sets the is_archived flag on a category.
// [traces-to: US-INC-02.1.03]
// [traces-to: US-INC-02.1.06]
func (r *CategoryRepo) SetArchived(ctx context.Context, tx pgx.Tx, id uuid.UUID, archived bool, version int) error {
	var sql string
	if archived {
		sql = `UPDATE categories SET is_archived = true, archived_at = now(),
			updated_at = now(), version = version + 1
		WHERE id = $1 AND version = $2 AND is_deleted = false`
	} else {
		sql = `UPDATE categories SET is_archived = false, archived_at = NULL,
			updated_at = now(), version = version + 1
		WHERE id = $1 AND version = $2 AND is_deleted = false`
	}

	tag, err := tx.Exec(ctx, sql, id, version)
	if err != nil {
		return fmt.Errorf("set category archived=%v: %w", archived, err)
	}
	if tag.RowsAffected() == 0 {
		return domain.ErrOptimisticLockConflict
	}
	return nil
}

// List returns categories as encoded JSON bytes.
// [traces-to: US-INC-02.1.05]
func (r *CategoryRepo) List(ctx context.Context, tx pgx.Tx, _ []byte) ([]byte, error) {
	cats, err := r.ListAll(ctx, tx)
	if err != nil {
		return nil, err
	}
	return json.Marshal(cats)
}

// MoveSubtree moves a category and all its descendants to a new parent.
// Updates the node's path and depth, then batch-updates all descendants
// by replacing the old path prefix with the new one.
// [traces-to: US-INC-02.1.04]
func (r *CategoryRepo) MoveSubtree(ctx context.Context, tx pgx.Tx, id uuid.UUID, newParentID *uuid.UUID) error {
	// Get the node being moved.
	node, err := r.GetByID(ctx, tx, id)
	if err != nil {
		return err
	}

	oldPath := node.Path

	// Compute new path and depth.
	var newPath string
	var newDepth int
	if newParentID == nil {
		newPath = "/" + id.String()
		newDepth = 0
	} else {
		parent, err := r.GetByID(ctx, tx, *newParentID)
		if err != nil {
			return fmt.Errorf("get new parent for move: %w", err)
		}
		// Check for circular reference: new parent cannot be a descendant of the node.
		if strings.HasPrefix(parent.Path, oldPath+"/") || parent.ID == id {
			return domain.ErrCategoryCircular
		}
		newPath = parent.Path + "/" + id.String()
		newDepth = parent.Depth + 1
	}

	depthDiff := newDepth - node.Depth

	// Update the node itself.
	if err := r.UpdatePath(ctx, tx, id, newPath, newDepth, newParentID); err != nil {
		return err
	}

	// Update all descendants: replace oldPath prefix with newPath.
	const descendantSQL = `UPDATE categories SET
		path = $1 || substring(path FROM $2),
		depth = depth + $3,
		updated_at = now(),
		version = version + 1
	WHERE path LIKE $4 AND id != $5 AND is_deleted = false`

	_, err = tx.Exec(ctx, descendantSQL,
		newPath,
		len(oldPath)+1, // substring FROM is 1-indexed
		depthDiff,
		oldPath+"/%",
		id,
	)
	if err != nil {
		return fmt.Errorf("update descendant paths: %w", err)
	}

	return nil
}

// scanCategories scans rows into a slice of categories.
func scanCategories(rows pgx.Rows) ([]*domain.Category, error) {
	var cats []*domain.Category
	for rows.Next() {
		cat := &domain.Category{}
		if err := rows.Scan(
			&cat.ID, &cat.CreatedAt, &cat.UpdatedAt, &cat.CreatedBy, &cat.UpdatedBy,
			&cat.IsDeleted, &cat.DeletedAt, &cat.Version, &cat.Name, &cat.Description,
			&cat.ParentID, &cat.Path, &cat.Depth, &cat.IsSelectable, &cat.IsArchived,
			&cat.ArchivedAt, &cat.SortOrder,
		); err != nil {
			return nil, fmt.Errorf("scan category row: %w", err)
		}
		cats = append(cats, cat)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate category rows: %w", err)
	}
	return cats, nil
}
