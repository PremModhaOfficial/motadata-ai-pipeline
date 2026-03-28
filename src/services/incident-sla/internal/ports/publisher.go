// Package ports defines event publishing interfaces for incident-sla.
// [traces-to: US-INC-05.2.01]
package ports

import (
	"context"

	"github.com/motadata/platform/services/incident-sla/internal/domain"
)

// SLAPublisher publishes SLA domain events via NATS JetStream.
type SLAPublisher interface {
	PublishTimerCreated(ctx context.Context, timer *domain.SLATimer) error
	PublishTimerPaused(ctx context.Context, timer *domain.SLATimer) error
	PublishTimerResumed(ctx context.Context, timer *domain.SLATimer) error
	PublishTimerBreached(ctx context.Context, timer *domain.SLATimer) error
	PublishTimerMet(ctx context.Context, timer *domain.SLATimer) error
	PublishEscalationTriggered(ctx context.Context, ruleID, levelID, incidentID, tenantID string) error
}
