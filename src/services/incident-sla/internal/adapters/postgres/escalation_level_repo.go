// Package postgres implements escalation level repository for incident-sla-service.
// [traces-to: US-INC-05.3.06]
// [traces-to: US-INC-05.3.05]
package postgres

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/motadata/platform/services/incident-sla/internal/domain"
)

// EscalationLevelRepo implements ports.EscalationLevelStorer.
type EscalationLevelRepo struct{}

// NewEscalationLevelRepo creates a new EscalationLevelRepo.
func NewEscalationLevelRepo() *EscalationLevelRepo { return &EscalationLevelRepo{} }

// Create inserts a new escalation level.
func (r *EscalationLevelRepo) Create(ctx context.Context, tx pgx.Tx, level *domain.EscalationLevel) error {
	sql := `INSERT INTO escalation_levels
		(id, created_at, updated_at, created_by, updated_by, version,
		 rule_id, level_number, threshold_type, threshold_value, description)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)`
	_, err := tx.Exec(ctx, sql,
		level.ID, level.CreatedAt, level.UpdatedAt, level.CreatedBy, level.UpdatedBy,
		level.Version, level.RuleID, level.LevelNumber, level.ThresholdType,
		level.ThresholdValue, level.Description)
	if err != nil {
		return fmt.Errorf("insert escalation_levels: %w", err)
	}
	return nil
}

// ListByRuleID returns all levels for a given rule, ordered by level_number.
func (r *EscalationLevelRepo) ListByRuleID(ctx context.Context, tx pgx.Tx, ruleID uuid.UUID) ([]*domain.EscalationLevel, error) {
	sql := `SELECT id, created_at, updated_at, created_by, updated_by, is_deleted, deleted_at,
		version, rule_id, level_number, threshold_type, threshold_value, description
		FROM escalation_levels WHERE rule_id = $1 AND is_deleted = false
		ORDER BY level_number ASC LIMIT 100`
	rows, err := tx.Query(ctx, sql, ruleID)
	if err != nil {
		return nil, fmt.Errorf("list escalation_levels by rule: %w", err)
	}
	defer rows.Close()

	var levels []*domain.EscalationLevel
	for rows.Next() {
		l := &domain.EscalationLevel{}
		if err := rows.Scan(
			&l.ID, &l.CreatedAt, &l.UpdatedAt, &l.CreatedBy, &l.UpdatedBy,
			&l.IsDeleted, &l.DeletedAt, &l.Version, &l.RuleID, &l.LevelNumber,
			&l.ThresholdType, &l.ThresholdValue, &l.Description); err != nil {
			return nil, fmt.Errorf("scan escalation_level: %w", err)
		}
		levels = append(levels, l)
	}
	return levels, nil
}

// DeleteByRuleID soft-deletes all levels for a rule.
func (r *EscalationLevelRepo) DeleteByRuleID(ctx context.Context, tx pgx.Tx, ruleID uuid.UUID) error {
	sql := `UPDATE escalation_levels SET is_deleted = true, deleted_at = now() WHERE rule_id = $1 AND is_deleted = false`
	_, err := tx.Exec(ctx, sql, ruleID)
	if err != nil {
		return fmt.Errorf("delete escalation_levels by rule: %w", err)
	}
	return nil
}
