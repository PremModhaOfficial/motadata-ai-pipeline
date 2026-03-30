// Package nats — event publishing via JetStream.
// [traces-to: ALL]
package nats

import (
	"context"
	"fmt"
	"log/slog"

	gonats "github.com/nats-io/nats.go"
	"github.com/vmihailenco/msgpack/v5"

	"github.com/motadata/platform/pkg/tenant"
)

// NATSEvent is the standard event envelope published to JetStream (MsgPack).
type NATSEvent struct {
	EventID   string      `msgpack:"event_id"`
	EventType string      `msgpack:"event_type"`
	TenantID  string      `msgpack:"tenant_id"`
	ActorID   string      `msgpack:"actor_id"`
	Timestamp string      `msgpack:"timestamp"`
	Payload   interface{} `msgpack:"payload"`
}

// NATSError represents an error in a NATS response envelope (MsgPack).
type NATSError struct {
	Code    string `msgpack:"code"`
	Message string `msgpack:"message"`
}

// PublishEvent publishes a domain event to JetStream via js.PublishMsg().
// Subject is derived from event fields: tenant.{tid}.{service}.{entity}.event.{action}
// where service.entity.action are parsed from EventType (format: "service.entity.action").
func (c *Client) PublishEvent(ctx context.Context, subject string, event *NATSEvent) (*gonats.PubAck, error) {
	data, err := msgpack.Marshal(event)
	if err != nil {
		return nil, fmt.Errorf("nats publish event marshal: %w", err)
	}

	msg := &gonats.Msg{
		Subject: subject,
		Data:    data,
		Header:  gonats.Header{},
	}

	// Inject tenant context from ctx into headers
	if tc, ok := tenant.FromContext(ctx); ok {
		tenant.InjectHeaders(msg, tc)
	}

	ack, err := c.js.PublishMsg(msg)
	if err != nil {
		return nil, fmt.Errorf("nats publish event %s: %w", subject, err)
	}

	if c.logger != nil {
		c.logger.Debug("event published",
			slog.String("subject", subject),
			slog.String("event_id", event.EventID),
			slog.String("event_type", event.EventType),
		)
	}
	return ack, nil
}

// BuildEventSubject builds a NATS event subject from parts.
// Format: tenant.{tenant_id}.{service}.{entity}.event.{action}
func BuildEventSubject(tenantID, service, entity, action string) string {
	return fmt.Sprintf("tenant.%s.%s.%s.event.%s", tenantID, service, entity, action)
}

// BuildRequestSubject builds a NATS request subject from parts.
// Format: tenant.{tenant_id}.{service}.{entity}.request.{action}
func BuildRequestSubject(tenantID, service, entity, action string) string {
	return fmt.Sprintf("tenant.%s.%s.%s.request.%s", tenantID, service, entity, action)
}

// RespondSuccess sends a MsgPack-encoded success response to a NATS request.
func RespondSuccess(msg *gonats.Msg, data interface{}) error {
	payload, err := msgpack.Marshal(data)
	if err != nil {
		return fmt.Errorf("respond success marshal: %w", err)
	}
	return msg.Respond(payload)
}

// RespondError sends a MsgPack-encoded error response to a NATS request.
func RespondError(msg *gonats.Msg, appErr *NATSError) error {
	payload, err := msgpack.Marshal(appErr)
	if err != nil {
		return fmt.Errorf("respond error marshal: %w", err)
	}
	resp := &gonats.Msg{
		Data:   payload,
		Header: gonats.Header{"Nats-Status": []string{"error"}},
	}
	return msg.RespondMsg(resp)
}
