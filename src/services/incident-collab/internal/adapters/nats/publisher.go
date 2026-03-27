// Package nats implements the NATS JetStream event publisher for incident-collab-service.
// [traces-to: scaffold]
package nats

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/google/uuid"
	sdknats "github.com/motadata/platform/pkg/sdk/nats"
	"github.com/motadata/platform/services/incident-collab/internal/domain"
)

// Publisher implements ports.EventPublisher via JetStream.
type Publisher struct {
	client *sdknats.NATSClient
}

// NewPublisher creates a new NATS event publisher.
func NewPublisher(client *sdknats.NATSClient) *Publisher {
	return &Publisher{client: client}
}

// PublishConversationAdded publishes a conversation.added event.
func (p *Publisher) PublishConversationAdded(ctx context.Context, tenantID string, entry *domain.ConversationEntry) error {
	return p.publish(ctx, tenantID, "conversation", "added", entry.ID.String(), entry.Version, entry)
}

// PublishWorklogAdded publishes a worklog.added event.
func (p *Publisher) PublishWorklogAdded(ctx context.Context, tenantID string, entry *domain.WorklogEntry) error {
	return p.publish(ctx, tenantID, "worklog", "added", entry.ID.String(), entry.Version, entry)
}

// PublishTaskCreated publishes a task.created event.
func (p *Publisher) PublishTaskCreated(ctx context.Context, tenantID string, task *domain.Task) error {
	return p.publish(ctx, tenantID, "task", "created", task.ID.String(), task.Version, task)
}

// PublishTaskUpdated publishes a task.updated event.
func (p *Publisher) PublishTaskUpdated(ctx context.Context, tenantID string, task *domain.Task) error {
	return p.publish(ctx, tenantID, "task", "updated", task.ID.String(), task.Version, task)
}

// PublishConversationUpdated publishes a conversation.updated event.
// [traces-to: US-INC-04.1.05]
func (p *Publisher) PublishConversationUpdated(ctx context.Context, tenantID string, entry *domain.ConversationEntry) error {
	return p.publish(ctx, tenantID, "conversation", "updated", entry.ID.String(), entry.Version, entry)
}

// PublishConversationDeleted publishes a conversation.deleted event.
// [traces-to: US-INC-04.1.06]
func (p *Publisher) PublishConversationDeleted(ctx context.Context, tenantID string, entryID uuid.UUID) error {
	return p.publish(ctx, tenantID, "conversation", "deleted", entryID.String(), 0, map[string]string{"id": entryID.String()})
}

// PublishConversationVisibilityChanged publishes a conversation.visibility-changed event.
// [traces-to: US-INC-04.1.08]
func (p *Publisher) PublishConversationVisibilityChanged(ctx context.Context, tenantID string, entryID uuid.UUID, newVisibility string) error {
	return p.publish(ctx, tenantID, "conversation", "visibility-changed", entryID.String(), 0, map[string]string{"id": entryID.String(), "visibility": newVisibility})
}

// PublishWorklogUpdated publishes a worklog.updated event.
// [traces-to: US-INC-04.2.02]
func (p *Publisher) PublishWorklogUpdated(ctx context.Context, tenantID string, entry *domain.WorklogEntry) error {
	return p.publish(ctx, tenantID, "worklog", "updated", entry.ID.String(), entry.Version, entry)
}

// PublishWorklogDeleted publishes a worklog.deleted event.
// [traces-to: US-INC-04.2.03]
func (p *Publisher) PublishWorklogDeleted(ctx context.Context, tenantID string, entryID uuid.UUID) error {
	return p.publish(ctx, tenantID, "worklog", "deleted", entryID.String(), 0, map[string]string{"id": entryID.String()})
}

// PublishWatcherNotify publishes a watcher.notify event.
// [traces-to: US-INC-04.3.06]
func (p *Publisher) PublishWatcherNotify(ctx context.Context, tenantID string, incidentID uuid.UUID, eventType string) error {
	return p.publish(ctx, tenantID, "watcher", "notify", incidentID.String(), 0, map[string]string{"incident_id": incidentID.String(), "event_type": eventType})
}

// PublishTaskDeleted publishes a task.deleted event.
// [traces-to: US-INC-04.4.03]
func (p *Publisher) PublishTaskDeleted(ctx context.Context, tenantID string, taskID uuid.UUID) error {
	return p.publish(ctx, tenantID, "task", "deleted", taskID.String(), 0, map[string]string{"id": taskID.String()})
}

func (p *Publisher) publish(ctx context.Context, tenantID, entity, action, aggID string, version int, payload any) error {
	subject := sdknats.BuildEventSubject(tenantID, "incident-collab", entity, action)
	data, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("marshal event payload: %w", err)
	}
	msgID := fmt.Sprintf("%s-%s-%d", aggID, action, version)
	_, err = p.client.PublishEvent(ctx, subject, data, msgID)
	if err != nil {
		return fmt.Errorf("publish %s event: %w", action, err)
	}
	return nil
}
