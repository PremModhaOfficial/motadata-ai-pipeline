// Package postgres implements custom field repository for incident-config-service.
// [traces-to: scaffold]
// [traces-to: US-INC-03.1.01]
// [traces-to: US-INC-03.1.02]
// [traces-to: US-INC-03.1.03]
// [traces-to: US-INC-03.1.04]
// [traces-to: US-INC-03.1.05]
// [traces-to: US-INC-03.1.06]
// [traces-to: US-INC-03.2.01]
// [traces-to: US-INC-03.2.02]
// [traces-to: US-INC-03.2.03]
// [traces-to: US-INC-03.2.04]
// [traces-to: US-INC-03.2.05]
// [traces-to: US-INC-03.2.06]
// [traces-to: US-INC-03.2.07]
package postgres

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/motadata/platform/services/incident-config/internal/domain"
)

// fieldColumns is the common SELECT column list for custom_field_definitions.
const fieldColumns = `id, created_at, updated_at, created_by, updated_by,
	is_deleted, deleted_at, version, field_key, label, field_type,
	hint_text, default_value, placeholder, sort_order, is_required,
	required_on_status, required_on_priority,
	min_value, max_value, max_length, visibility,
	visible_on_create, visible_on_detail, visible_on_list,
	mandatory_on_create, mandatory_before_close, validation_rules`

// CustomFieldRepo implements ports.CustomFieldStorer.
type CustomFieldRepo struct{}

// NewCustomFieldRepo creates a new CustomFieldRepo.
func NewCustomFieldRepo() *CustomFieldRepo { return &CustomFieldRepo{} }

// Create inserts a new custom field.
func (r *CustomFieldRepo) Create(ctx context.Context, tx pgx.Tx, field *domain.CustomField) error {
	const sql = `INSERT INTO custom_field_definitions (
		id, created_at, updated_at, created_by, updated_by,
		is_deleted, version, field_key, label, field_type,
		hint_text, default_value, placeholder, sort_order, is_required,
		required_on_status, required_on_priority,
		min_value, max_value, max_length, visibility,
		visible_on_create, visible_on_detail, visible_on_list,
		mandatory_on_create, mandatory_before_close, validation_rules
	) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10,
		$11, $12, $13, $14, $15, $16, $17, $18, $19, $20,
		$21, $22, $23, $24, $25, $26, $27)`

	_, err := tx.Exec(ctx, sql,
		field.ID, field.CreatedAt, field.UpdatedAt, field.CreatedBy, field.UpdatedBy,
		field.IsDeleted, field.Version, field.FieldKey, field.Label, field.FieldType,
		field.HintText, field.DefaultValue, field.Placeholder, field.SortOrder, field.IsRequired,
		field.RequiredOnStatus, field.RequiredOnPriority,
		field.MinValue, field.MaxValue, field.MaxLength, field.Visibility,
		field.VisibleOnCreate, field.VisibleOnDetail, field.VisibleOnList,
		field.MandatoryOnCreate, field.MandatoryBeforeClose, field.ValidationRules,
	)
	if err != nil {
		return fmt.Errorf("insert custom field: %w", err)
	}
	return nil
}

// ExistsByFieldKey checks if a custom field with the given field_key exists.
func (r *CustomFieldRepo) ExistsByFieldKey(ctx context.Context, tx pgx.Tx, fieldKey string) (bool, error) {
	const sql = `SELECT EXISTS(SELECT 1 FROM custom_field_definitions WHERE field_key = $1 AND is_deleted = false)`
	var exists bool
	if err := tx.QueryRow(ctx, sql, fieldKey).Scan(&exists); err != nil {
		return false, fmt.Errorf("check field key uniqueness: %w", err)
	}
	return exists, nil
}

// GetByID retrieves a custom field by ID.
func (r *CustomFieldRepo) GetByID(ctx context.Context, tx pgx.Tx, id uuid.UUID) (*domain.CustomField, error) {
	sql := `SELECT ` + fieldColumns + ` FROM custom_field_definitions WHERE id = $1 AND is_deleted = false`

	f := &domain.CustomField{}
	err := tx.QueryRow(ctx, sql, id).Scan(
		&f.ID, &f.CreatedAt, &f.UpdatedAt, &f.CreatedBy, &f.UpdatedBy,
		&f.IsDeleted, &f.DeletedAt, &f.Version, &f.FieldKey, &f.Label, &f.FieldType,
		&f.HintText, &f.DefaultValue, &f.Placeholder, &f.SortOrder, &f.IsRequired,
		&f.RequiredOnStatus, &f.RequiredOnPriority,
		&f.MinValue, &f.MaxValue, &f.MaxLength, &f.Visibility,
		&f.VisibleOnCreate, &f.VisibleOnDetail, &f.VisibleOnList,
		&f.MandatoryOnCreate, &f.MandatoryBeforeClose, &f.ValidationRules,
	)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, domain.ErrCustomFieldNotFound
		}
		return nil, fmt.Errorf("get custom field by id: %w", err)
	}
	return f, nil
}

// Update modifies a custom field with optimistic locking.
// [traces-to: US-INC-03.1.02]
// [traces-to: US-INC-03.2.01]
// [traces-to: US-INC-03.2.02]
// [traces-to: US-INC-03.2.03]
// [traces-to: US-INC-03.2.04]
// [traces-to: US-INC-03.2.05]
// [traces-to: US-INC-03.2.06]
func (r *CustomFieldRepo) Update(ctx context.Context, tx pgx.Tx, field *domain.CustomField) error {
	const sql = `UPDATE custom_field_definitions SET
		updated_at = $1, updated_by = $2, label = $3, hint_text = $4,
		default_value = $5, placeholder = $6, sort_order = $7, is_required = $8,
		required_on_status = $9, required_on_priority = $10,
		min_value = $11, max_value = $12, max_length = $13,
		visibility = $14,
		visible_on_create = $15, visible_on_detail = $16, visible_on_list = $17,
		mandatory_on_create = $18, mandatory_before_close = $19,
		validation_rules = $20,
		version = version + 1
	WHERE id = $21 AND version = $22 AND is_deleted = false`

	tag, err := tx.Exec(ctx, sql,
		field.UpdatedAt, field.UpdatedBy, field.Label, field.HintText,
		field.DefaultValue, field.Placeholder, field.SortOrder, field.IsRequired,
		field.RequiredOnStatus, field.RequiredOnPriority,
		field.MinValue, field.MaxValue, field.MaxLength,
		field.Visibility,
		field.VisibleOnCreate, field.VisibleOnDetail, field.VisibleOnList,
		field.MandatoryOnCreate, field.MandatoryBeforeClose,
		field.ValidationRules,
		field.ID, field.Version,
	)
	if err != nil {
		return fmt.Errorf("update custom field: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return domain.ErrOptimisticLockConflict
	}
	return nil
}

// SoftDelete marks a custom field as deleted.
// [traces-to: US-INC-03.1.03]
func (r *CustomFieldRepo) SoftDelete(ctx context.Context, tx pgx.Tx, id uuid.UUID, version int) error {
	const sql = `UPDATE custom_field_definitions SET is_deleted = true, deleted_at = now(), version = version + 1
	WHERE id = $1 AND version = $2 AND is_deleted = false`

	tag, err := tx.Exec(ctx, sql, id, version)
	if err != nil {
		return fmt.Errorf("soft delete custom field: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return domain.ErrOptimisticLockConflict
	}
	return nil
}

// Restore un-deletes a soft-deleted custom field.
// [traces-to: US-INC-03.1.06]
func (r *CustomFieldRepo) Restore(ctx context.Context, tx pgx.Tx, id uuid.UUID, version int) error {
	const sql = `UPDATE custom_field_definitions SET
		is_deleted = false, deleted_at = NULL, updated_at = now(), version = version + 1
	WHERE id = $1 AND version = $2 AND is_deleted = true`

	tag, err := tx.Exec(ctx, sql, id, version)
	if err != nil {
		return fmt.Errorf("restore custom field: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return domain.ErrOptimisticLockConflict
	}
	return nil
}

// List returns custom fields as a JSON-encoded paginated result.
// [traces-to: US-INC-03.1.05]
func (r *CustomFieldRepo) List(ctx context.Context, tx pgx.Tx, queryJSON []byte) ([]byte, error) {
	// Parse pagination from queryJSON.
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

	countSQL := `SELECT count(*) FROM custom_field_definitions WHERE is_deleted = false`
	var total int
	if err := tx.QueryRow(ctx, countSQL).Scan(&total); err != nil {
		return nil, fmt.Errorf("count custom fields: %w", err)
	}

	sql := `SELECT ` + fieldColumns + `
	FROM custom_field_definitions WHERE is_deleted = false
	ORDER BY sort_order ASC, created_at DESC
	LIMIT $1 OFFSET $2`

	rows, err := tx.Query(ctx, sql, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("list custom fields: %w", err)
	}
	defer rows.Close()

	var fields []*domain.CustomField
	for rows.Next() {
		f := &domain.CustomField{}
		if err := rows.Scan(
			&f.ID, &f.CreatedAt, &f.UpdatedAt, &f.CreatedBy, &f.UpdatedBy,
			&f.IsDeleted, &f.DeletedAt, &f.Version, &f.FieldKey, &f.Label, &f.FieldType,
			&f.HintText, &f.DefaultValue, &f.Placeholder, &f.SortOrder, &f.IsRequired,
			&f.RequiredOnStatus, &f.RequiredOnPriority,
			&f.MinValue, &f.MaxValue, &f.MaxLength, &f.Visibility,
			&f.VisibleOnCreate, &f.VisibleOnDetail, &f.VisibleOnList,
			&f.MandatoryOnCreate, &f.MandatoryBeforeClose, &f.ValidationRules,
		); err != nil {
			return nil, fmt.Errorf("scan custom field row: %w", err)
		}
		fields = append(fields, f)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate custom field rows: %w", err)
	}

	result := struct {
		Items []*domain.CustomField `json:"items"`
		Total int                   `json:"total"`
		Limit int                   `json:"limit"`
		Offset int                  `json:"offset"`
	}{
		Items:  fields,
		Total:  total,
		Limit:  limit,
		Offset: offset,
	}
	if result.Items == nil {
		result.Items = []*domain.CustomField{}
	}

	return json.Marshal(result)
}

// ListActive returns all active (non-deleted) custom fields ordered by sort_order.
// [traces-to: US-INC-03.3.01]
func (r *CustomFieldRepo) ListActive(ctx context.Context, tx pgx.Tx) ([]*domain.CustomField, error) {
	sql := `SELECT ` + fieldColumns + `
	FROM custom_field_definitions WHERE is_deleted = false
	ORDER BY sort_order ASC, created_at DESC
	LIMIT 1000`

	rows, err := tx.Query(ctx, sql)
	if err != nil {
		return nil, fmt.Errorf("list active custom fields: %w", err)
	}
	defer rows.Close()

	var fields []*domain.CustomField
	for rows.Next() {
		f := &domain.CustomField{}
		if err := rows.Scan(
			&f.ID, &f.CreatedAt, &f.UpdatedAt, &f.CreatedBy, &f.UpdatedBy,
			&f.IsDeleted, &f.DeletedAt, &f.Version, &f.FieldKey, &f.Label, &f.FieldType,
			&f.HintText, &f.DefaultValue, &f.Placeholder, &f.SortOrder, &f.IsRequired,
			&f.RequiredOnStatus, &f.RequiredOnPriority,
			&f.MinValue, &f.MaxValue, &f.MaxLength, &f.Visibility,
			&f.VisibleOnCreate, &f.VisibleOnDetail, &f.VisibleOnList,
			&f.MandatoryOnCreate, &f.MandatoryBeforeClose, &f.ValidationRules,
		); err != nil {
			return nil, fmt.Errorf("scan active custom field row: %w", err)
		}
		fields = append(fields, f)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate active custom field rows: %w", err)
	}
	return fields, nil
}

// Reorder updates sort_order for multiple fields in the given order.
// [traces-to: US-INC-03.1.05]
func (r *CustomFieldRepo) Reorder(ctx context.Context, tx pgx.Tx, fieldIDs []uuid.UUID) error {
	const sql = `UPDATE custom_field_definitions SET sort_order = $1, updated_at = now() WHERE id = $2 AND is_deleted = false`

	for i, id := range fieldIDs {
		_, err := tx.Exec(ctx, sql, i+1, id)
		if err != nil {
			return fmt.Errorf("reorder field %s: %w", id, err)
		}
	}
	return nil
}
