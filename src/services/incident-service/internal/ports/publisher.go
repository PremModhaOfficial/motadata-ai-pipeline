// Package ports defines event publishing interfaces for the incident service.
// [traces-to: ALL]
package ports

import (
	"context"

	natspkg "github.com/motadata/platform/pkg/nats"
)

// EventPublisher defines the interface for publishing domain events via JetStream.
type EventPublisher interface {
	PublishEvent(ctx context.Context, subject string, event *natspkg.NATSEvent) error
}
