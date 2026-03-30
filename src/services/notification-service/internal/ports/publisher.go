// Package ports defines event publishing and SMTP interfaces for the notification service.
// [traces-to: ALL]
package ports

import (
	"context"

	natspkg "github.com/motadata/platform/pkg/nats"
)

// EventPublisher defines the interface for publishing domain events.
type EventPublisher interface {
	PublishEvent(ctx context.Context, subject string, event *natspkg.NATSEvent) error
}

// SMTPSender defines the interface for sending emails.
type SMTPSender interface {
	Send(ctx context.Context, host string, port int, username, password, from, to, subject, body string, useTLS bool) error
	TestConnection(ctx context.Context, host string, port int, username, password string, useTLS bool) error
}
