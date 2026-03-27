// Package ports defines the event publisher interface for incident-collab-service.
// [traces-to: scaffold]
// [traces-to: US-INC-04.1.05]
// [traces-to: US-INC-04.1.06]
// [traces-to: US-INC-04.1.08]
// [traces-to: US-INC-04.2.02]
// [traces-to: US-INC-04.2.03]
// [traces-to: US-INC-04.3.06]
// [traces-to: US-INC-04.4.02]
// [traces-to: US-INC-04.4.04]
// [traces-to: US-INC-04.4.06]
package ports

import (
	"context"

	"github.com/google/uuid"
	"github.com/motadata/platform/services/incident-collab/internal/domain"
)

// EventPublisher defines the interface for publishing domain events via NATS JetStream.
type EventPublisher interface {
	PublishConversationAdded(ctx context.Context, tenantID string, entry *domain.ConversationEntry) error
	PublishConversationUpdated(ctx context.Context, tenantID string, entry *domain.ConversationEntry) error
	PublishConversationDeleted(ctx context.Context, tenantID string, entryID uuid.UUID) error
	PublishConversationVisibilityChanged(ctx context.Context, tenantID string, entryID uuid.UUID, newVisibility string) error
	PublishWorklogAdded(ctx context.Context, tenantID string, entry *domain.WorklogEntry) error
	PublishWorklogUpdated(ctx context.Context, tenantID string, entry *domain.WorklogEntry) error
	PublishWorklogDeleted(ctx context.Context, tenantID string, entryID uuid.UUID) error
	PublishWatcherNotify(ctx context.Context, tenantID string, incidentID uuid.UUID, eventType string) error
	PublishTaskCreated(ctx context.Context, tenantID string, task *domain.Task) error
	PublishTaskUpdated(ctx context.Context, tenantID string, task *domain.Task) error
	PublishTaskDeleted(ctx context.Context, tenantID string, taskID uuid.UUID) error
}
