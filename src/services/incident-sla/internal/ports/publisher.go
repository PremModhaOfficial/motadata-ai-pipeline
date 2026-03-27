// Package ports defines the event publisher interface for incident-sla-service.
// [traces-to: scaffold]
package ports

import (
	"context"

	"github.com/google/uuid"
)

// EventPublisher defines the interface for publishing SLA domain events.
type EventPublisher interface {
	PublishSLABreached(ctx context.Context, tenantID string, incidentID uuid.UUID, slaType string) error
	PublishThresholdWarning(ctx context.Context, tenantID string, incidentID uuid.UUID, slaType string, percentElapsed int) error
	PublishEscalationExecuted(ctx context.Context, tenantID string, incidentID, ruleID uuid.UUID, level int) error
}
