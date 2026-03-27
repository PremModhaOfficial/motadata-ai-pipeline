// Package postgres implements incident link repository for incident-core-service.
// [traces-to: US-INC-01.5.01]
// [traces-to: US-INC-01.5.02]
// [traces-to: US-INC-01.5.03]
package postgres

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/motadata/platform/services/incident-core/internal/domain"
)

// LinkRepo implements ports.LinkStorer using PostgreSQL.
type LinkRepo struct{}

// NewLinkRepo creates a new LinkRepo.
func NewLinkRepo() *LinkRepo {
	return &LinkRepo{}
}

// Create inserts a new incident link.
// [traces-to: US-INC-01.5.01]
// [traces-to: US-INC-01.5.04]
// [traces-to: US-INC-01.5.05]
func (r *LinkRepo) Create(ctx context.Context, tx pgx.Tx, link *domain.IncidentLink) error {
	_, err := tx.Exec(ctx, `
		INSERT INTO incident_links (
			id, created_at, updated_at, created_by, updated_by,
			is_deleted, version, source_id, target_id, target_type, link_type
		) VALUES (
			$1, $2, $3, $4, $5,
			$6, $7, $8, $9, $10, $11
		)`,
		link.ID, link.CreatedAt, link.UpdatedAt, link.CreatedBy, link.UpdatedBy,
		link.IsDeleted, link.Version, link.SourceID, link.TargetID, link.TargetType, link.LinkType,
	)
	if err != nil {
		return fmt.Errorf("link repo create: %w", err)
	}
	return nil
}

// SoftDelete marks a link as deleted.
// [traces-to: US-INC-01.5.03]
func (r *LinkRepo) SoftDelete(ctx context.Context, tx pgx.Tx, id uuid.UUID, version int) error {
	ct, err := tx.Exec(ctx, `
		UPDATE incident_links SET is_deleted = true, deleted_at = now(), updated_at = now()
		WHERE id = $1 AND version = $2 AND is_deleted = false`, id, version)
	if err != nil {
		return fmt.Errorf("link repo soft delete: %w", err)
	}
	if ct.RowsAffected() == 0 {
		return domain.ErrLinkNotFound
	}
	return nil
}

// ListByIncident returns links for an incident (where it is source OR target) as JSON bytes.
// [traces-to: US-INC-01.5.02]
// [traces-to: US-INC-01.5.06]
func (r *LinkRepo) ListByIncident(ctx context.Context, tx pgx.Tx, incidentID uuid.UUID, queryJSON []byte) ([]byte, error) {
	// Parse optional pagination from queryJSON.
	limit, offset := parsePagination(queryJSON)

	rows, err := tx.Query(ctx, `
		SELECT id, created_at, updated_at, created_by, updated_by,
			is_deleted, deleted_at, version, source_id, target_id, target_type, link_type
		FROM incident_links
		WHERE (source_id = $1 OR target_id = $1) AND is_deleted = false
		ORDER BY created_at DESC
		LIMIT $2 OFFSET $3`,
		incidentID, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("link repo list by incident: %w", err)
	}
	defer rows.Close()

	var links []*domain.IncidentLink
	for rows.Next() {
		l := &domain.IncidentLink{}
		if err := rows.Scan(
			&l.ID, &l.CreatedAt, &l.UpdatedAt, &l.CreatedBy, &l.UpdatedBy,
			&l.IsDeleted, &l.DeletedAt, &l.Version, &l.SourceID, &l.TargetID, &l.TargetType, &l.LinkType,
		); err != nil {
			return nil, fmt.Errorf("link repo scan: %w", err)
		}
		links = append(links, l)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("link repo rows: %w", err)
	}

	data, err := json.Marshal(links)
	if err != nil {
		return nil, fmt.Errorf("link repo marshal: %w", err)
	}
	return data, nil
}
