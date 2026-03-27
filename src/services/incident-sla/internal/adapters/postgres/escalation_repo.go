// Package postgres implements escalation rule repository for incident-sla-service.
// [traces-to: US-INC-05.3.01]
// [traces-to: US-INC-05.3.02]
// [traces-to: US-INC-05.3.03]
// [traces-to: US-INC-05.3.09]
package postgres

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/motadata/platform/services/incident-sla/internal/domain"
)

// EscalationRuleRepo implements ports.EscalationRuleStorer.
type EscalationRuleRepo struct{}

// NewEscalationRuleRepo creates a new EscalationRuleRepo.
func NewEscalationRuleRepo() *EscalationRuleRepo { return &EscalationRuleRepo{} }

// Create inserts a new escalation rule.
func (r *EscalationRuleRepo) Create(ctx context.Context, tx pgx.Tx, rule *domain.EscalationRule) error {
	sql := `INSERT INTO escalation_rules
		(id, created_at, updated_at, created_by, updated_by, version,
		 name, priority, sla_type, is_active, description)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)`
	_, err := tx.Exec(ctx, sql,
		rule.ID, rule.CreatedAt, rule.UpdatedAt, rule.CreatedBy, rule.UpdatedBy,
		rule.Version, rule.Name, rule.Priority, rule.SLAType, rule.IsActive,
		rule.Description)
	if err != nil {
		return fmt.Errorf("insert escalation_rules: %w", err)
	}
	return nil
}

// GetByID retrieves an escalation rule by ID.
func (r *EscalationRuleRepo) GetByID(ctx context.Context, tx pgx.Tx, id uuid.UUID) (*domain.EscalationRule, error) {
	sql := `SELECT id, created_at, updated_at, created_by, updated_by, is_deleted, deleted_at,
		version, name, priority, sla_type, is_active, description
		FROM escalation_rules WHERE id = $1 AND is_deleted = false`
	row := tx.QueryRow(ctx, sql, id)
	rule := &domain.EscalationRule{}
	err := row.Scan(
		&rule.ID, &rule.CreatedAt, &rule.UpdatedAt, &rule.CreatedBy, &rule.UpdatedBy,
		&rule.IsDeleted, &rule.DeletedAt, &rule.Version, &rule.Name,
		&rule.Priority, &rule.SLAType, &rule.IsActive, &rule.Description)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, domain.ErrEscalationRuleNotFound
		}
		return nil, fmt.Errorf("get escalation_rules by id: %w", err)
	}
	return rule, nil
}

// Update modifies a rule with optimistic locking.
func (r *EscalationRuleRepo) Update(ctx context.Context, tx pgx.Tx, rule *domain.EscalationRule) error {
	sql := `UPDATE escalation_rules
		SET updated_at = $1, updated_by = $2, version = version + 1,
		    name = $3, priority = $4, sla_type = $5, is_active = $6, description = $7
		WHERE id = $8 AND version = $9 AND is_deleted = false`
	tag, err := tx.Exec(ctx, sql,
		rule.UpdatedAt, rule.UpdatedBy, rule.Name, rule.Priority, rule.SLAType,
		rule.IsActive, rule.Description, rule.ID, rule.Version)
	if err != nil {
		return fmt.Errorf("update escalation_rules: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return domain.ErrOptimisticLockConflict
	}
	return nil
}

// SoftDelete marks a rule as deleted.
func (r *EscalationRuleRepo) SoftDelete(ctx context.Context, tx pgx.Tx, id uuid.UUID, version int) error {
	sql := `UPDATE escalation_rules
		SET is_deleted = true, deleted_at = now(), updated_at = now()
		WHERE id = $1 AND version = $2 AND is_deleted = false`
	tag, err := tx.Exec(ctx, sql, id, version)
	if err != nil {
		return fmt.Errorf("soft delete escalation_rules: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return domain.ErrOptimisticLockConflict
	}
	return nil
}

// List returns escalation rules as encoded bytes.
func (r *EscalationRuleRepo) List(ctx context.Context, tx pgx.Tx, queryJSON []byte) ([]byte, error) {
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
		name, priority, sla_type, is_active, description
		FROM escalation_rules WHERE is_deleted = false
		ORDER BY created_at DESC LIMIT $1 OFFSET $2`
	rows, err := tx.Query(ctx, sql, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("list escalation_rules: %w", err)
	}
	defer rows.Close()

	var results []map[string]any
	for rows.Next() {
		rule := &domain.EscalationRule{}
		if err := rows.Scan(&rule.ID, &rule.CreatedAt, &rule.UpdatedAt, &rule.CreatedBy,
			&rule.UpdatedBy, &rule.Version, &rule.Name, &rule.Priority,
			&rule.SLAType, &rule.IsActive, &rule.Description); err != nil {
			return nil, fmt.Errorf("scan escalation_rules: %w", err)
		}
		results = append(results, map[string]any{
			"id": rule.ID, "created_at": rule.CreatedAt, "updated_at": rule.UpdatedAt,
			"created_by": rule.CreatedBy, "updated_by": rule.UpdatedBy, "version": rule.Version,
			"name": rule.Name, "priority": rule.Priority, "sla_type": rule.SLAType,
			"is_active": rule.IsActive, "description": rule.Description,
		})
	}
	if results == nil {
		results = []map[string]any{}
	}

	data, err := json.Marshal(results)
	if err != nil {
		return nil, fmt.Errorf("marshal escalation_rules list: %w", err)
	}
	return data, nil
}
