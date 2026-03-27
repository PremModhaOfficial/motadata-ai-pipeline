// Package application provides watchlist use case orchestration.
// [traces-to: US-INC-04.3.01]
// [traces-to: US-INC-04.3.02]
// [traces-to: US-INC-04.3.03]
// [traces-to: US-INC-04.3.04]
// [traces-to: US-INC-04.3.05]
// [traces-to: US-INC-04.3.06]
package application

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	sdkdb "github.com/motadata/platform/pkg/sdk/database"
	"github.com/motadata/platform/services/incident-collab/internal/domain"
	"github.com/motadata/platform/services/incident-collab/internal/ports"
)

// WatchlistAppService orchestrates watcher use cases.
type WatchlistAppService struct {
	pool      *pgxpool.Pool
	watchers  ports.WatchlistStorer
	publisher ports.EventPublisher
}

// NewWatchlistAppService creates a new WatchlistAppService.
func NewWatchlistAppService(pool *pgxpool.Pool, watchers ports.WatchlistStorer, publisher ports.EventPublisher) *WatchlistAppService {
	return &WatchlistAppService{pool: pool, watchers: watchers, publisher: publisher}
}

// Add adds a user to the incident watchlist.
// [traces-to: US-INC-04.3.01]
func (s *WatchlistAppService) Add(ctx context.Context, schemaName, tenantID string, incidentID, userID, actorID uuid.UUID) error {
	entry := domain.NewWatchlistEntry(incidentID, userID, actorID)

	return sdkdb.WithTenant(ctx, s.pool, schemaName, func(ctx context.Context, tx pgx.Tx) error {
		return s.watchers.Add(ctx, tx, entry)
	})
}

// Remove removes a user from the incident watchlist.
// [traces-to: US-INC-04.3.02]
func (s *WatchlistAppService) Remove(ctx context.Context, schemaName string, incidentID, userID uuid.UUID) error {
	return sdkdb.WithTenant(ctx, s.pool, schemaName, func(ctx context.Context, tx pgx.Tx) error {
		return s.watchers.Remove(ctx, tx, incidentID, userID)
	})
}

// IsWatching checks if a user is watching an incident.
// [traces-to: US-INC-04.3.03]
func (s *WatchlistAppService) IsWatching(ctx context.Context, schemaName string, incidentID, userID uuid.UUID) (bool, error) {
	var watching bool
	err := sdkdb.WithTenant(ctx, s.pool, schemaName, func(ctx context.Context, tx pgx.Tx) error {
		var err error
		watching, err = s.watchers.Exists(ctx, tx, incidentID, userID)
		return err
	})
	return watching, err
}

// ListByIncident returns watchers for an incident.
// [traces-to: US-INC-04.3.04]
func (s *WatchlistAppService) ListByIncident(ctx context.Context, schemaName string, incidentID uuid.UUID, queryJSON []byte) ([]byte, error) {
	var result []byte
	err := sdkdb.WithTenant(ctx, s.pool, schemaName, func(ctx context.Context, tx pgx.Tx) error {
		var err error
		result, err = s.watchers.ListByIncident(ctx, tx, incidentID, queryJSON)
		return err
	})
	return result, err
}

// BulkAdd adds multiple users to the incident watchlist, skipping duplicates.
// [traces-to: US-INC-04.3.05]
func (s *WatchlistAppService) BulkAdd(ctx context.Context, schemaName, tenantID string, incidentID uuid.UUID, userIDs []uuid.UUID, actorID uuid.UUID) (int, error) {
	entries := make([]*domain.WatchlistEntry, len(userIDs))
	for i, uid := range userIDs {
		entries[i] = domain.NewWatchlistEntry(incidentID, uid, actorID)
	}

	var inserted int
	err := sdkdb.WithTenant(ctx, s.pool, schemaName, func(ctx context.Context, tx pgx.Tx) error {
		var err error
		inserted, err = s.watchers.BulkAdd(ctx, tx, entries)
		return err
	})
	return inserted, err
}

// NotifyWatchers publishes a watcher notification event.
// [traces-to: US-INC-04.3.06]
func (s *WatchlistAppService) NotifyWatchers(ctx context.Context, tenantID string, incidentID uuid.UUID, eventType string) error {
	if s.publisher != nil {
		return s.publisher.PublishWatcherNotify(ctx, tenantID, incidentID, eventType)
	}
	return nil
}
