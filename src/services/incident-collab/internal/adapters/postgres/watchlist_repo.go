// Package postgres implements watchlist repository for incident-collab-service.
// [traces-to: US-INC-04.3.01]
// [traces-to: US-INC-04.3.02]
// [traces-to: US-INC-04.3.03]
// [traces-to: US-INC-04.3.04]
// [traces-to: US-INC-04.3.05]
package postgres

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/motadata/platform/services/incident-collab/internal/domain"
)

// WatchlistRepo implements ports.WatchlistStorer.
type WatchlistRepo struct{}

// NewWatchlistRepo creates a new WatchlistRepo.
func NewWatchlistRepo() *WatchlistRepo { return &WatchlistRepo{} }

// Add inserts a new watcher entry. Returns ErrDuplicateWatcher on unique constraint violation.
func (r *WatchlistRepo) Add(ctx context.Context, tx pgx.Tx, entry *domain.WatchlistEntry) error {
	const sql = `INSERT INTO watchers
		(id, created_at, updated_at, created_by, updated_by, is_deleted, version,
		 incident_id, user_id, notification_pref)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)`

	_, err := tx.Exec(ctx, sql,
		entry.ID, entry.CreatedAt, entry.UpdatedAt, entry.CreatedBy, entry.UpdatedBy,
		entry.IsDeleted, entry.Version,
		entry.IncidentID, entry.UserID, entry.NotificationPref,
	)
	if err != nil {
		if isDuplicateKeyError(err) {
			return domain.ErrDuplicateWatcher
		}
		return fmt.Errorf("insert watcher: %w", err)
	}
	return nil
}

// Remove deletes a watcher entry by incident and user (soft delete).
// [traces-to: US-INC-04.3.02]
func (r *WatchlistRepo) Remove(ctx context.Context, tx pgx.Tx, incidentID, userID uuid.UUID) error {
	const sql = `UPDATE watchers
		SET is_deleted = true, deleted_at = now(), version = version + 1
		WHERE incident_id = $1 AND user_id = $2 AND is_deleted = false`

	ct, err := tx.Exec(ctx, sql, incidentID, userID)
	if err != nil {
		return fmt.Errorf("remove watcher: %w", err)
	}
	if ct.RowsAffected() == 0 {
		return domain.ErrWatcherNotFound
	}
	return nil
}

// Exists checks if a user is watching an incident.
// [traces-to: US-INC-04.3.03]
func (r *WatchlistRepo) Exists(ctx context.Context, tx pgx.Tx, incidentID, userID uuid.UUID) (bool, error) {
	const sql = `SELECT EXISTS(
		SELECT 1 FROM watchers
		WHERE incident_id = $1 AND user_id = $2 AND is_deleted = false)`

	var exists bool
	err := tx.QueryRow(ctx, sql, incidentID, userID).Scan(&exists)
	if err != nil {
		return false, fmt.Errorf("check watcher exists: %w", err)
	}
	return exists, nil
}

// ListByIncident returns watchers for an incident as encoded bytes.
// [traces-to: US-INC-04.3.04]
func (r *WatchlistRepo) ListByIncident(ctx context.Context, tx pgx.Tx, incidentID uuid.UUID, queryJSON []byte) ([]byte, error) {
	const sql = `SELECT id, created_at, updated_at, created_by, updated_by, version,
		incident_id, user_id, notification_pref
		FROM watchers
		WHERE incident_id = $1 AND is_deleted = false
		ORDER BY created_at DESC
		LIMIT 100`

	rows, err := tx.Query(ctx, sql, incidentID)
	if err != nil {
		return nil, fmt.Errorf("list watchers: %w", err)
	}
	defer rows.Close()

	result, err := scanToMapSlice(rows)
	if err != nil {
		return nil, fmt.Errorf("scan watchers: %w", err)
	}
	return marshalResult(result)
}

// BulkAdd inserts multiple watcher entries, skipping duplicates. Returns count of inserted.
// [traces-to: US-INC-04.3.05]
func (r *WatchlistRepo) BulkAdd(ctx context.Context, tx pgx.Tx, entries []*domain.WatchlistEntry) (int, error) {
	inserted := 0
	for _, entry := range entries {
		err := r.Add(ctx, tx, entry)
		if err != nil {
			if errors.Is(err, domain.ErrDuplicateWatcher) {
				continue // skip duplicates
			}
			return inserted, fmt.Errorf("bulk add watcher: %w", err)
		}
		inserted++
	}
	return inserted, nil
}

// isDuplicateKeyError checks if the error is a PostgreSQL unique violation (23505).
func isDuplicateKeyError(err error) bool {
	if err == nil {
		return false
	}
	var pgErr interface{ SQLState() string }
	if errors.As(err, &pgErr) {
		return pgErr.SQLState() == "23505"
	}
	return strings.Contains(err.Error(), "duplicate key") ||
		strings.Contains(err.Error(), "unique constraint")
}
