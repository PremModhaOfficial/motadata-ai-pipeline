// Package nats implements the NATS JetStream event publisher for incident-core-service.
// [traces-to: scaffold]
package nats

import (
	"context"
	"encoding/json"
	"fmt"

	sdknats "github.com/motadata/platform/pkg/sdk/nats"
	"github.com/motadata/platform/services/incident-core/internal/domain"
)

// Publisher implements ports.EventPublisher via JetStream.
type Publisher struct {
	client *sdknats.NATSClient
}

// NewPublisher creates a new NATS event publisher.
func NewPublisher(client *sdknats.NATSClient) *Publisher {
	return &Publisher{client: client}
}

// PublishIncidentCreated publishes an incident.created event.
func (p *Publisher) PublishIncidentCreated(ctx context.Context, tenantID string, inc *domain.Incident) error {
	return p.publish(ctx, tenantID, "incident", "created", inc.ID.String(), inc.Version, inc)
}

// PublishIncidentUpdated publishes an incident.updated event.
func (p *Publisher) PublishIncidentUpdated(ctx context.Context, tenantID string, inc *domain.Incident) error {
	return p.publish(ctx, tenantID, "incident", "updated", inc.ID.String(), inc.Version, inc)
}

// PublishIncidentStatusChanged publishes an incident.status-changed event.
func (p *Publisher) PublishIncidentStatusChanged(ctx context.Context, tenantID string, inc *domain.Incident, oldStatus string) error {
	payload := map[string]any{
		"incident_id": inc.ID.String(),
		"old_status":  oldStatus,
		"new_status":  inc.Status,
		"priority":    inc.Priority,
		"assignee_id": inc.AssigneeID,
	}
	return p.publish(ctx, tenantID, "incident", "status-changed", inc.ID.String(), inc.Version, payload)
}

// PublishIncidentAssigned publishes an incident.assigned event.
func (p *Publisher) PublishIncidentAssigned(ctx context.Context, tenantID string, inc *domain.Incident) error {
	return p.publish(ctx, tenantID, "incident", "assigned", inc.ID.String(), inc.Version, inc)
}

// PublishIncidentDeleted publishes an incident.deleted event.
func (p *Publisher) PublishIncidentDeleted(ctx context.Context, tenantID string, incidentID string) error {
	payload := map[string]string{"incident_id": incidentID}
	return p.publish(ctx, tenantID, "incident", "deleted", incidentID, 0, payload)
}

func (p *Publisher) publish(ctx context.Context, tenantID, entity, action, aggID string, version int, payload any) error {
	subject := sdknats.BuildEventSubject(tenantID, "incident-core", entity, action)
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
