// Package ports defines the event publisher interface for incident-core-service.
// [traces-to: scaffold]
package ports

import (
	"context"

	"github.com/motadata/platform/services/incident-core/internal/domain"
)

// EventPublisher defines the interface for publishing domain events via NATS JetStream.
type EventPublisher interface {
	// PublishIncidentCreated publishes an incident.created event.
	PublishIncidentCreated(ctx context.Context, tenantID string, inc *domain.Incident) error
	// PublishIncidentUpdated publishes an incident.updated event.
	PublishIncidentUpdated(ctx context.Context, tenantID string, inc *domain.Incident) error
	// PublishIncidentStatusChanged publishes an incident.status-changed event.
	PublishIncidentStatusChanged(ctx context.Context, tenantID string, inc *domain.Incident, oldStatus string) error
	// PublishIncidentAssigned publishes an incident.assigned event.
	PublishIncidentAssigned(ctx context.Context, tenantID string, inc *domain.Incident) error
	// PublishIncidentDeleted publishes an incident.deleted event.
	PublishIncidentDeleted(ctx context.Context, tenantID string, incidentID string) error
}
