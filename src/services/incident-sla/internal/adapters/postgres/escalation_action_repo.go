// Package postgres implements escalation action repository for incident-sla-service.
// [traces-to: US-INC-05.3.07]
// [traces-to: US-INC-05.3.08]
package postgres

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/motadata/platform/services/incident-sla/internal/domain"
)

// EscalationActionRepo implements ports.EscalationActionStorer.
type EscalationActionRepo struct{}

// NewEscalationActionRepo creates a new EscalationActionRepo.
func NewEscalationActionRepo() *EscalationActionRepo { return &EscalationActionRepo{} }

// Create inserts a new escalation action.
func (r *EscalationActionRepo) Create(ctx context.Context, tx pgx.Tx, action *domain.EscalationAction) error {
	sql := `INSERT INTO escalation_actions
		(id, created_at, updated_at, created_by, updated_by, version,
		 level_id, action_type, action_config, sort_order)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)`
	_, err := tx.Exec(ctx, sql,
		action.ID, action.CreatedAt, action.UpdatedAt, action.CreatedBy, action.UpdatedBy,
		action.Version, action.LevelID, action.ActionType, action.ActionConfig,
		action.SortOrder)
	if err != nil {
		return fmt.Errorf("insert escalation_actions: %w", err)
	}
	return nil
}

// ListByLevelID returns all actions for a given level, ordered by sort_order.
func (r *EscalationActionRepo) ListByLevelID(ctx context.Context, tx pgx.Tx, levelID uuid.UUID) ([]*domain.EscalationAction, error) {
	sql := `SELECT id, created_at, updated_at, created_by, updated_by, is_deleted, deleted_at,
		version, level_id, action_type, action_config, sort_order
		FROM escalation_actions WHERE level_id = $1 AND is_deleted = false
		ORDER BY sort_order ASC LIMIT 100`
	rows, err := tx.Query(ctx, sql, levelID)
	if err != nil {
		return nil, fmt.Errorf("list escalation_actions by level: %w", err)
	}
	defer rows.Close()

	var actions []*domain.EscalationAction
	for rows.Next() {
		a := &domain.EscalationAction{}
		if err := rows.Scan(
			&a.ID, &a.CreatedAt, &a.UpdatedAt, &a.CreatedBy, &a.UpdatedBy,
			&a.IsDeleted, &a.DeletedAt, &a.Version, &a.LevelID,
			&a.ActionType, &a.ActionConfig, &a.SortOrder); err != nil {
			return nil, fmt.Errorf("scan escalation_action: %w", err)
		}
		actions = append(actions, a)
	}
	return actions, nil
}

// DeleteByLevelID soft-deletes all actions for a level.
func (r *EscalationActionRepo) DeleteByLevelID(ctx context.Context, tx pgx.Tx, levelID uuid.UUID) error {
	sql := `UPDATE escalation_actions SET is_deleted = true, deleted_at = now() WHERE level_id = $1 AND is_deleted = false`
	_, err := tx.Exec(ctx, sql, levelID)
	if err != nil {
		return fmt.Errorf("delete escalation_actions by level: %w", err)
	}
	return nil
}
