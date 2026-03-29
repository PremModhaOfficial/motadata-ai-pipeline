// Package ports defines event publishing interfaces for the SLA service.
// [traces-to: US-INC-05.0.01, US-INC-05.1.01, US-INC-05.3.01]
package ports

import (
	"context"

	natspkg "github.com/motadata/platform/pkg/nats"
)

// EventPublisher defines the interface for publishing domain events.
type EventPublisher interface {
	PublishEvent(ctx context.Context, subject string, event *natspkg.NATSEvent) error
}
