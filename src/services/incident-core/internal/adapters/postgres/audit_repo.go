// Package postgres implements audit entry repository for incident-core-service.
// [traces-to: US-INC-01.1.07]
// [traces-to: US-INC-01.4.01]
// [traces-to: US-INC-01.4.02]
// [traces-to: US-INC-01.4.03]
// [traces-to: US-INC-01.4.04]
// [traces-to: US-INC-01.4.05]
package postgres

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/motadata/platform/services/incident-core/internal/domain"
)

// AuditRepo implements ports.AuditStorer using PostgreSQL.
type AuditRepo struct{}

// NewAuditRepo creates a new AuditRepo.
func NewAuditRepo() *AuditRepo {
	return &AuditRepo{}
}

// Create inserts a new audit entry within a tenant-scoped transaction.
// [traces-to: US-INC-01.1.07]
func (r *AuditRepo) Create(ctx context.Context, tx pgx.Tx, entry *domain.AuditEntry) error {
	_, err := tx.Exec(ctx, `
		INSERT INTO audit_entries (
			id, created_at, created_by, updated_at, updated_by,
			is_deleted, version, incident_id, event_type,
			actor_id, actor_type, field_name, old_value, new_value, metadata
		) VALUES (
			$1, $2, $3, $4, $5,
			$6, $7, $8, $9,
			$10, $11, $12, $13, $14, $15
		)`,
		entry.ID, entry.CreatedAt, entry.CreatedBy, entry.UpdatedAt, entry.UpdatedBy,
		entry.IsDeleted, entry.Version, entry.IncidentID, entry.EventType,
		entry.ActorID, entry.ActorType, entry.FieldName, entry.OldValue, entry.NewValue, entry.Metadata,
	)
	if err != nil {
		return fmt.Errorf("audit repo create: %w", err)
	}
	return nil
}

// auditQueryFilters represents optional filters for audit listing.
type auditQueryFilters struct {
	Limit      int        `json:"limit"`
	Offset     int        `json:"offset"`
	ActionType string     `json:"action_type"`
	UserID     *uuid.UUID `json:"user_id"`
	DateFrom   *time.Time `json:"date_from"`
	DateTo     *time.Time `json:"date_to"`
}

// ListByIncident returns audit entries for an incident as JSON bytes.
// Supports filters: action_type, user_id, date_from, date_to with pagination.
// [traces-to: US-INC-01.4.01]
// [traces-to: US-INC-01.4.02]
// [traces-to: US-INC-01.4.03]
// [traces-to: US-INC-01.4.04]
// [traces-to: US-INC-01.4.05]
func (r *AuditRepo) ListByIncident(ctx context.Context, tx pgx.Tx, incidentID uuid.UUID, queryJSON []byte) ([]byte, error) {
	filters := auditQueryFilters{Limit: defaultLimit, Offset: 0}
	if len(queryJSON) > 0 {
		_ = json.Unmarshal(queryJSON, &filters)
	}
	if filters.Limit <= 0 {
		filters.Limit = defaultLimit
	}
	if filters.Limit > maxLimit {
		filters.Limit = maxLimit
	}
	if filters.Offset < 0 {
		filters.Offset = 0
	}

	// Build dynamic WHERE clause.
	var conditions []string
	var args []any
	argIdx := 1

	conditions = append(conditions, fmt.Sprintf("incident_id = $%d", argIdx))
	args = append(args, incidentID)
	argIdx++

	conditions = append(conditions, "is_deleted = false")

	if filters.ActionType != "" {
		conditions = append(conditions, fmt.Sprintf("event_type = $%d", argIdx))
		args = append(args, filters.ActionType)
		argIdx++
	}
	if filters.UserID != nil {
		conditions = append(conditions, fmt.Sprintf("actor_id = $%d", argIdx))
		args = append(args, *filters.UserID)
		argIdx++
	}
	if filters.DateFrom != nil {
		conditions = append(conditions, fmt.Sprintf("created_at >= $%d", argIdx))
		args = append(args, *filters.DateFrom)
		argIdx++
	}
	if filters.DateTo != nil {
		conditions = append(conditions, fmt.Sprintf("created_at <= $%d", argIdx))
		args = append(args, *filters.DateTo)
		argIdx++
	}

	query := fmt.Sprintf(`
		SELECT id, created_at, created_by, updated_at, updated_by,
			is_deleted, deleted_at, version, incident_id, event_type,
			actor_id, actor_type, field_name, old_value, new_value, metadata
		FROM audit_entries
		WHERE %s
		ORDER BY created_at DESC
		LIMIT $%d OFFSET $%d`,
		strings.Join(conditions, " AND "), argIdx, argIdx+1)

	args = append(args, filters.Limit, filters.Offset)

	rows, err := tx.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("audit repo list by incident: %w", err)
	}
	defer rows.Close()

	var entries []*domain.AuditEntry
	for rows.Next() {
		e := &domain.AuditEntry{}
		if err := rows.Scan(
			&e.ID, &e.CreatedAt, &e.CreatedBy, &e.UpdatedAt, &e.UpdatedBy,
			&e.IsDeleted, &e.DeletedAt, &e.Version, &e.IncidentID, &e.EventType,
			&e.ActorID, &e.ActorType, &e.FieldName, &e.OldValue, &e.NewValue, &e.Metadata,
		); err != nil {
			return nil, fmt.Errorf("audit repo scan: %w", err)
		}
		entries = append(entries, e)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("audit repo rows: %w", err)
	}

	data, err := json.Marshal(entries)
	if err != nil {
		return nil, fmt.Errorf("audit repo marshal: %w", err)
	}
	return data, nil
}
