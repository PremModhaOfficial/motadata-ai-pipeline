// Package ports defines event publishing interfaces for incident-collab.
// [traces-to: US-INC-04.1.01]
package ports

import (
	"context"

	"github.com/motadata/platform/services/incident-collab/internal/domain"
)

// CollabPublisher publishes domain events via NATS JetStream.
type CollabPublisher interface {
	PublishConversationAdded(ctx context.Context, entry *domain.ConversationEntry) error
	PublishConversationUpdated(ctx context.Context, entry *domain.ConversationEntry) error
	PublishConversationDeleted(ctx context.Context, id, incidentID, tenantID string) error
	PublishWorklogAdded(ctx context.Context, entry *domain.WorklogEntry) error
	PublishWorklogUpdated(ctx context.Context, entry *domain.WorklogEntry) error
	PublishWorklogDeleted(ctx context.Context, id, incidentID, tenantID string) error
	PublishWatcherAdded(ctx context.Context, watcher *domain.Watcher) error
	PublishWatcherRemoved(ctx context.Context, incidentID, userID, tenantID string) error
	PublishTaskCreated(ctx context.Context, task *domain.Task) error
	PublishTaskUpdated(ctx context.Context, task *domain.Task) error
	PublishTaskDeleted(ctx context.Context, id, incidentID, tenantID string) error
	PublishTaskTransitioned(ctx context.Context, task *domain.Task, oldStatus, newStatus domain.TaskStatus) error
}
