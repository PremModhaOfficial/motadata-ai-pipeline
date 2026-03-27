// Package nats implements event subscription handlers for incident-core-service.
// [traces-to: scaffold]
package nats

import (
	"context"
	"log/slog"

	"github.com/nats-io/nats.go/jetstream"

	sdknats "github.com/motadata/platform/pkg/sdk/nats"
)

// EventHandler handles inbound domain events from other services.
type EventHandler struct {
	client *sdknats.NATSClient
}

// NewEventHandler creates a new EventHandler.
func NewEventHandler(client *sdknats.NATSClient) *EventHandler {
	return &EventHandler{client: client}
}

// RegisterAll registers JetStream queue subscriptions for event handlers.
func (h *EventHandler) RegisterAll(ctx context.Context) error {
	events := []struct {
		stream  string
		subject string
		queue   string
		handler jetstream.MessageHandler
	}{
		{"INCIDENT_COLLAB", "tenant.*.incident-collab.*.event.*", "incident-core-collab-events", h.handleCollabEvent},
		{"INCIDENT_SLA", "tenant.*.incident-sla.*.event.*", "incident-core-sla-events", h.handleSLAEvent},
	}

	for _, e := range events {
		if err := h.client.QueueSubscribeEvent(ctx, e.stream, e.subject, e.queue, e.handler); err != nil {
			slog.Warn("failed to subscribe to event stream (may not exist yet)", "stream", e.stream, "error", err)
		}
	}
	return nil
}

func (h *EventHandler) handleCollabEvent(msg jetstream.Msg) {
	slog.Debug("received collab event", "subject", msg.Subject())
	_ = msg.Ack()
}

func (h *EventHandler) handleSLAEvent(msg jetstream.Msg) {
	slog.Debug("received SLA event", "subject", msg.Subject())
	_ = msg.Ack()
}
