// Package postgres implements the PostgreSQL repository adapters for incident-collab-service.
// [traces-to: US-INC-04.1.01]
// [traces-to: US-INC-04.1.02]
// [traces-to: US-INC-04.1.03]
// [traces-to: US-INC-04.1.05]
// [traces-to: US-INC-04.1.06]
// [traces-to: US-INC-04.1.07]
// [traces-to: US-INC-04.1.08]
package postgres

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/motadata/platform/services/incident-collab/internal/domain"
)

// ConversationRepo implements ports.ConversationStorer.
type ConversationRepo struct{}

// NewConversationRepo creates a new ConversationRepo.
func NewConversationRepo() *ConversationRepo { return &ConversationRepo{} }

// Create inserts a new conversation entry.
func (r *ConversationRepo) Create(ctx context.Context, tx pgx.Tx, entry *domain.ConversationEntry) error {
	const sql = `INSERT INTO conversation_entries
		(id, created_at, updated_at, created_by, updated_by, is_deleted, version,
		 incident_id, author_id, body, visibility, content_type, attachments)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13)`

	_, err := tx.Exec(ctx, sql,
		entry.ID, entry.CreatedAt, entry.UpdatedAt, entry.CreatedBy, entry.UpdatedBy,
		entry.IsDeleted, entry.Version,
		entry.IncidentID, entry.AuthorID, entry.Body, entry.Visibility,
		entry.ContentType, entry.Attachments,
	)
	if err != nil {
		return fmt.Errorf("insert conversation entry: %w", err)
	}
	return nil
}

// GetByID retrieves a conversation entry by ID.
// [traces-to: US-INC-04.1.05]
func (r *ConversationRepo) GetByID(ctx context.Context, tx pgx.Tx, id uuid.UUID) (*domain.ConversationEntry, error) {
	const sql = `SELECT id, created_at, updated_at, created_by, updated_by, is_deleted,
		version, incident_id, author_id, body, visibility, content_type,
		edited_at, edited_by, attachments
		FROM conversation_entries
		WHERE id = $1 AND is_deleted = false`

	var entry domain.ConversationEntry
	err := tx.QueryRow(ctx, sql, id).Scan(
		&entry.ID, &entry.CreatedAt, &entry.UpdatedAt, &entry.CreatedBy, &entry.UpdatedBy,
		&entry.IsDeleted, &entry.Version, &entry.IncidentID, &entry.AuthorID,
		&entry.Body, &entry.Visibility, &entry.ContentType,
		&entry.EditedAt, &entry.EditedBy, &entry.Attachments,
	)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, domain.ErrConversationNotFound
		}
		return nil, fmt.Errorf("get conversation entry by id: %w", err)
	}
	return &entry, nil
}

// Update modifies a conversation entry with optimistic locking.
func (r *ConversationRepo) Update(ctx context.Context, tx pgx.Tx, entry *domain.ConversationEntry) error {
	const sql = `UPDATE conversation_entries
		SET updated_at = $1, updated_by = $2, body = $3, visibility = $4,
		    content_type = $5, edited_at = $6, edited_by = $7, attachments = $8,
		    version = version + 1
		WHERE id = $9 AND version = $10 AND is_deleted = false`

	now := time.Now().UTC()
	ct, err := tx.Exec(ctx, sql,
		now, entry.UpdatedBy, entry.Body, entry.Visibility,
		entry.ContentType, &now, entry.EditedBy, entry.Attachments,
		entry.ID, entry.Version,
	)
	if err != nil {
		return fmt.Errorf("update conversation entry: %w", err)
	}
	if ct.RowsAffected() == 0 {
		return domain.ErrOptimisticLockConflict
	}
	return nil
}

// SoftDelete marks a conversation entry as deleted.
func (r *ConversationRepo) SoftDelete(ctx context.Context, tx pgx.Tx, id uuid.UUID, version int) error {
	const sql = `UPDATE conversation_entries
		SET is_deleted = true, deleted_at = now(), version = version + 1
		WHERE id = $1 AND version = $2 AND is_deleted = false`

	ct, err := tx.Exec(ctx, sql, id, version)
	if err != nil {
		return fmt.Errorf("soft delete conversation entry: %w", err)
	}
	if ct.RowsAffected() == 0 {
		return domain.ErrConversationNotFound
	}
	return nil
}

// ListByIncident returns conversation entries for an incident as encoded bytes.
// [traces-to: US-INC-04.1.03]
func (r *ConversationRepo) ListByIncident(ctx context.Context, tx pgx.Tx, incidentID uuid.UUID, queryJSON []byte) ([]byte, error) {
	const sql = `SELECT id, created_at, updated_at, created_by, updated_by, version,
		incident_id, author_id, body, visibility, content_type, edited_at, edited_by, attachments
		FROM conversation_entries
		WHERE incident_id = $1 AND is_deleted = false
		ORDER BY created_at DESC
		LIMIT 100`

	rows, err := tx.Query(ctx, sql, incidentID)
	if err != nil {
		return nil, fmt.Errorf("list conversation entries: %w", err)
	}
	defer rows.Close()

	result, err := scanToMapSlice(rows)
	if err != nil {
		return nil, fmt.Errorf("scan conversation entries: %w", err)
	}
	return marshalResult(result)
}

// CountByIncident returns the count of non-deleted conversation entries for an incident.
// [traces-to: US-INC-04.1.07]
func (r *ConversationRepo) CountByIncident(ctx context.Context, tx pgx.Tx, incidentID uuid.UUID) (int64, error) {
	const sql = `SELECT COUNT(*) FROM conversation_entries
		WHERE incident_id = $1 AND is_deleted = false`

	var count int64
	err := tx.QueryRow(ctx, sql, incidentID).Scan(&count)
	if err != nil {
		return 0, fmt.Errorf("count conversation entries: %w", err)
	}
	return count, nil
}

// UpdateVisibility changes the visibility of a conversation entry.
// [traces-to: US-INC-04.1.08]
func (r *ConversationRepo) UpdateVisibility(ctx context.Context, tx pgx.Tx, id uuid.UUID, visibility string, version int) error {
	const sql = `UPDATE conversation_entries
		SET visibility = $1, updated_at = now(), version = version + 1
		WHERE id = $2 AND version = $3 AND is_deleted = false`

	ct, err := tx.Exec(ctx, sql, visibility, id, version)
	if err != nil {
		return fmt.Errorf("update conversation visibility: %w", err)
	}
	if ct.RowsAffected() == 0 {
		return domain.ErrConversationNotFound
	}
	return nil
}
