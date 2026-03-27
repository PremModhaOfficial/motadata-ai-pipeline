// Package ports defines the port interfaces for incident-collab-service.
// [traces-to: scaffold]
// [traces-to: US-INC-04.1.02]
// [traces-to: US-INC-04.1.03]
// [traces-to: US-INC-04.1.05]
// [traces-to: US-INC-04.1.06]
// [traces-to: US-INC-04.1.07]
// [traces-to: US-INC-04.1.08]
// [traces-to: US-INC-04.2.02]
// [traces-to: US-INC-04.2.03]
// [traces-to: US-INC-04.2.04]
// [traces-to: US-INC-04.2.05]
// [traces-to: US-INC-04.2.06]
// [traces-to: US-INC-04.3.02]
// [traces-to: US-INC-04.3.03]
// [traces-to: US-INC-04.3.04]
// [traces-to: US-INC-04.3.05]
// [traces-to: US-INC-04.4.02]
// [traces-to: US-INC-04.4.03]
// [traces-to: US-INC-04.4.04]
// [traces-to: US-INC-04.4.05]
// [traces-to: US-INC-04.4.06]
// [traces-to: US-INC-04.4.07]
package ports

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/motadata/platform/services/incident-collab/internal/domain"
)

// ConversationStorer defines the repository interface for ConversationEntry.
type ConversationStorer interface {
	Create(ctx context.Context, tx pgx.Tx, entry *domain.ConversationEntry) error
	GetByID(ctx context.Context, tx pgx.Tx, id uuid.UUID) (*domain.ConversationEntry, error)
	Update(ctx context.Context, tx pgx.Tx, entry *domain.ConversationEntry) error
	SoftDelete(ctx context.Context, tx pgx.Tx, id uuid.UUID, version int) error
	ListByIncident(ctx context.Context, tx pgx.Tx, incidentID uuid.UUID, queryJSON []byte) ([]byte, error)
	CountByIncident(ctx context.Context, tx pgx.Tx, incidentID uuid.UUID) (int64, error)
	UpdateVisibility(ctx context.Context, tx pgx.Tx, id uuid.UUID, visibility string, version int) error
}

// WorklogStorer defines the repository interface for WorklogEntry.
type WorklogStorer interface {
	Create(ctx context.Context, tx pgx.Tx, entry *domain.WorklogEntry) error
	GetByID(ctx context.Context, tx pgx.Tx, id uuid.UUID) (*domain.WorklogEntry, error)
	Update(ctx context.Context, tx pgx.Tx, entry *domain.WorklogEntry) error
	SoftDelete(ctx context.Context, tx pgx.Tx, id uuid.UUID, version int) error
	ListByIncident(ctx context.Context, tx pgx.Tx, incidentID uuid.UUID, queryJSON []byte) ([]byte, error)
	SumTimeSpent(ctx context.Context, tx pgx.Tx, incidentID uuid.UUID) (int64, error)
	SumByDateRange(ctx context.Context, tx pgx.Tx, incidentID uuid.UUID, from, to time.Time) (int64, error)
}

// WatchlistStorer defines the repository interface for WatchlistEntry.
type WatchlistStorer interface {
	Add(ctx context.Context, tx pgx.Tx, entry *domain.WatchlistEntry) error
	Remove(ctx context.Context, tx pgx.Tx, incidentID, userID uuid.UUID) error
	Exists(ctx context.Context, tx pgx.Tx, incidentID, userID uuid.UUID) (bool, error)
	ListByIncident(ctx context.Context, tx pgx.Tx, incidentID uuid.UUID, queryJSON []byte) ([]byte, error)
	BulkAdd(ctx context.Context, tx pgx.Tx, entries []*domain.WatchlistEntry) (int, error)
}

// TaskStorer defines the repository interface for Task.
type TaskStorer interface {
	Create(ctx context.Context, tx pgx.Tx, task *domain.Task) error
	Update(ctx context.Context, tx pgx.Tx, task *domain.Task) error
	GetByID(ctx context.Context, tx pgx.Tx, id uuid.UUID) (*domain.Task, error)
	SoftDelete(ctx context.Context, tx pgx.Tx, id uuid.UUID, version int) error
	ListByIncident(ctx context.Context, tx pgx.Tx, incidentID uuid.UUID, queryJSON []byte) ([]byte, error)
	CountByStatus(ctx context.Context, tx pgx.Tx, incidentID uuid.UUID) (total int, completed int, err error)
}
