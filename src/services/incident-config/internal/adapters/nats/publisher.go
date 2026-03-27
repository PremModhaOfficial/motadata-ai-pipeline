// Package nats implements the NATS JetStream event publisher for incident-config-service.
// [traces-to: scaffold]
package nats

import (
	"context"
	"encoding/json"
	"fmt"

	sdknats "github.com/motadata/platform/pkg/sdk/nats"
	"github.com/motadata/platform/services/incident-config/internal/domain"
)

// Publisher implements ports.EventPublisher.
type Publisher struct {
	client *sdknats.NATSClient
}

// NewPublisher creates a new NATS event publisher.
func NewPublisher(client *sdknats.NATSClient) *Publisher {
	return &Publisher{client: client}
}

// PublishCategoryCreated publishes a category.created event.
func (p *Publisher) PublishCategoryCreated(ctx context.Context, tenantID string, cat *domain.Category) error {
	return p.publish(ctx, tenantID, "category", "created", cat.ID.String(), cat.Version, cat)
}

// PublishCategoryUpdated publishes a category.updated event.
func (p *Publisher) PublishCategoryUpdated(ctx context.Context, tenantID string, cat *domain.Category) error {
	return p.publish(ctx, tenantID, "category", "updated", cat.ID.String(), cat.Version, cat)
}

// PublishCustomFieldCreated publishes a custom-field.created event.
func (p *Publisher) PublishCustomFieldCreated(ctx context.Context, tenantID string, field *domain.CustomField) error {
	return p.publish(ctx, tenantID, "custom-field", "created", field.ID.String(), field.Version, field)
}

// PublishCustomFieldUpdated publishes a custom-field.updated event.
func (p *Publisher) PublishCustomFieldUpdated(ctx context.Context, tenantID string, field *domain.CustomField) error {
	return p.publish(ctx, tenantID, "custom-field", "updated", field.ID.String(), field.Version, field)
}

func (p *Publisher) publish(ctx context.Context, tenantID, entity, action, aggID string, version int, payload any) error {
	subject := sdknats.BuildEventSubject(tenantID, "incident-config", entity, action)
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
