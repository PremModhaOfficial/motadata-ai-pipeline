// Package nats provides JetStream event publishing for the notification service.
// [traces-to: ALL]
package nats

import (
	"context"

	natspkg "github.com/motadata/platform/pkg/nats"
)

// Publisher publishes notification domain events via JetStream.
type Publisher struct {
	client *natspkg.Client
}

// NewPublisher creates a new event Publisher.
func NewPublisher(client *natspkg.Client) *Publisher {
	return &Publisher{client: client}
}

// PublishEvent publishes a domain event to JetStream.
func (p *Publisher) PublishEvent(ctx context.Context, subject string, event *natspkg.NATSEvent) error {
	_, err := p.client.PublishEvent(ctx, subject, event)
	return err
}
