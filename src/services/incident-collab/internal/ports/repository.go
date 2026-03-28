// Package ports defines interfaces for incident-collab adapters.
// [traces-to: US-INC-04.1.01, US-INC-04.2.01, US-INC-04.3.01, US-INC-04.4.01]
package ports

import (
	"context"

	"github.com/motadata/platform/services/incident-collab/internal/domain"
)

// ConversationRepository defines data access for conversation entries via DAL.
type ConversationRepository interface {
	Create(ctx context.Context, entry *domain.ConversationEntry) error
	GetByID(ctx context.Context, id string) (*domain.ConversationEntry, error)
	Update(ctx context.Context, entry *domain.ConversationEntry) error
	SoftDelete(ctx context.Context, id string) error
	ListByIncident(ctx context.Context, incidentID string) ([]domain.ConversationEntry, error)
}

// WorklogRepository defines data access for worklog entries via DAL.
type WorklogRepository interface {
	Create(ctx context.Context, entry *domain.WorklogEntry) error
	GetByID(ctx context.Context, id string) (*domain.WorklogEntry, error)
	Update(ctx context.Context, entry *domain.WorklogEntry) error
	Delete(ctx context.Context, id string) error
	ListByIncident(ctx context.Context, incidentID string) ([]domain.WorklogEntry, error)
}

// WatcherRepository defines data access for watchers via DAL.
type WatcherRepository interface {
	Add(ctx context.Context, watcher *domain.Watcher) error
	Remove(ctx context.Context, incidentID, userID string) error
	ListByIncident(ctx context.Context, incidentID string) ([]domain.Watcher, error)
	Exists(ctx context.Context, incidentID, userID string) (bool, error)
}

// TaskRepository defines data access for tasks via DAL.
type TaskRepository interface {
	Create(ctx context.Context, task *domain.Task) error
	GetByID(ctx context.Context, id string) (*domain.Task, error)
	Update(ctx context.Context, task *domain.Task) error
	Delete(ctx context.Context, id string) error
	ListByIncident(ctx context.Context, incidentID string, statusFilter *domain.TaskStatus) ([]domain.Task, error)
}
