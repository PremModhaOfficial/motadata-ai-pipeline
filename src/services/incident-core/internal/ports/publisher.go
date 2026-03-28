// Package ports defines event publishing interfaces for incident-core.
// [traces-to: US-INC-01.1.01]
package ports

import (
	"context"

	"github.com/motadata/platform/services/incident-core/internal/domain"
)

// EventPublisher publishes domain events via NATS JetStream.
type EventPublisher interface {
	PublishIncidentCreated(ctx context.Context, incident *domain.Incident) error
	PublishIncidentUpdated(ctx context.Context, incident *domain.Incident, changes map[string]interface{}) error
	PublishIncidentStatusChanged(ctx context.Context, incident *domain.Incident, oldStatus, newStatus domain.IncidentStatus) error
	PublishIncidentAssigned(ctx context.Context, incident *domain.Incident, assigneeID string) error
	PublishIncidentDeleted(ctx context.Context, incidentID, tenantID string) error
}
