// Package nats implements event subscription handlers for incident-sla-service.
// [traces-to: US-INC-05.2.01]
// [traces-to: US-INC-05.2.02]
// [traces-to: US-INC-05.2.09]
package nats

import (
	"context"
	"encoding/json"
	"log/slog"
	"strings"

	"github.com/google/uuid"
	"github.com/nats-io/nats.go/jetstream"

	sdknats "github.com/motadata/platform/pkg/sdk/nats"
	"github.com/motadata/platform/services/incident-sla/internal/application"
)

// EventHandler handles inbound domain events from incident-core-service.
type EventHandler struct {
	client *sdknats.NATSClient
	timers *application.SLATimerAppService
}

// NewEventHandler creates a new EventHandler.
func NewEventHandler(client *sdknats.NATSClient, timers *application.SLATimerAppService) *EventHandler {
	return &EventHandler{client: client, timers: timers}
}

// RegisterAll registers JetStream queue subscriptions for incident-core events.
func (h *EventHandler) RegisterAll(ctx context.Context) error {
	events := []struct {
		stream  string
		subject string
		queue   string
		handler jetstream.MessageHandler
	}{
		{"INCIDENT_CORE", "tenant.*.incident-core.incident.event.created", "sla-inc-created", h.handleIncidentCreated},
		{"INCIDENT_CORE", "tenant.*.incident-core.incident.event.status-changed", "sla-inc-status-changed", h.handleIncidentStatusChanged},
		{"INCIDENT_CORE", "tenant.*.incident-core.incident.event.priority-changed", "sla-inc-priority-changed", h.handleIncidentPriorityChanged},
	}

	for _, e := range events {
		if err := h.client.QueueSubscribeEvent(ctx, e.stream, e.subject, e.queue, e.handler); err != nil {
			slog.Warn("failed to subscribe to event stream (may not exist yet)", "stream", e.stream, "subject", e.subject, "error", err)
		}
	}
	return nil
}

// extractTenantFromSubject extracts tenant_id from subject "tenant.{tid}.incident-core.incident.event.xxx".
func extractTenantFromSubject(subject string) string {
	parts := strings.Split(subject, ".")
	if len(parts) >= 2 {
		return parts[1]
	}
	return ""
}

type incidentCreatedEvent struct {
	IncidentID string `json:"incident_id"`
	Priority   string `json:"priority"`
	SchemaName string `json:"schema_name"`
}

func (h *EventHandler) handleIncidentCreated(msg jetstream.Msg) {
	slog.Debug("received incident.created event", "subject", msg.Subject())

	var evt incidentCreatedEvent
	if err := json.Unmarshal(msg.Data(), &evt); err != nil {
		slog.Error("unmarshal incident.created event", "error", err)
		_ = msg.Ack()
		return
	}

	tenantID := extractTenantFromSubject(msg.Subject())
	schemaName := evt.SchemaName
	if schemaName == "" {
		schemaName = "t_00000000" // fallback for dev
	}

	incidentID, err := uuid.Parse(evt.IncidentID)
	if err != nil {
		slog.Error("parse incident_id", "error", err)
		_ = msg.Ack()
		return
	}

	if err := h.timers.HandleIncidentCreated(context.Background(), schemaName, tenantID, incidentID, evt.Priority); err != nil {
		slog.Error("handle incident created", "incident_id", evt.IncidentID, "error", err)
		_ = msg.Nak()
		return
	}

	_ = msg.Ack()
}

type incidentStatusChangedEvent struct {
	IncidentID string `json:"incident_id"`
	NewStatus  string `json:"new_status"`
	SchemaName string `json:"schema_name"`
}

func (h *EventHandler) handleIncidentStatusChanged(msg jetstream.Msg) {
	slog.Debug("received incident.status-changed event", "subject", msg.Subject())

	var evt incidentStatusChangedEvent
	if err := json.Unmarshal(msg.Data(), &evt); err != nil {
		slog.Error("unmarshal incident.status-changed event", "error", err)
		_ = msg.Ack()
		return
	}

	tenantID := extractTenantFromSubject(msg.Subject())
	schemaName := evt.SchemaName
	if schemaName == "" {
		schemaName = "t_00000000"
	}

	incidentID, err := uuid.Parse(evt.IncidentID)
	if err != nil {
		slog.Error("parse incident_id", "error", err)
		_ = msg.Ack()
		return
	}

	if err := h.timers.HandleStatusChanged(context.Background(), schemaName, tenantID, incidentID, evt.NewStatus); err != nil {
		slog.Error("handle status changed", "incident_id", evt.IncidentID, "error", err)
		_ = msg.Nak()
		return
	}

	_ = msg.Ack()
}

type incidentPriorityChangedEvent struct {
	IncidentID  string `json:"incident_id"`
	NewPriority string `json:"new_priority"`
	SchemaName  string `json:"schema_name"`
}

func (h *EventHandler) handleIncidentPriorityChanged(msg jetstream.Msg) {
	slog.Debug("received incident.priority-changed event", "subject", msg.Subject())

	var evt incidentPriorityChangedEvent
	if err := json.Unmarshal(msg.Data(), &evt); err != nil {
		slog.Error("unmarshal incident.priority-changed event", "error", err)
		_ = msg.Ack()
		return
	}

	tenantID := extractTenantFromSubject(msg.Subject())
	schemaName := evt.SchemaName
	if schemaName == "" {
		schemaName = "t_00000000"
	}

	incidentID, err := uuid.Parse(evt.IncidentID)
	if err != nil {
		slog.Error("parse incident_id", "error", err)
		_ = msg.Ack()
		return
	}

	if err := h.timers.HandlePriorityChanged(context.Background(), schemaName, tenantID, incidentID, evt.NewPriority); err != nil {
		slog.Error("handle priority changed", "incident_id", evt.IncidentID, "error", err)
		_ = msg.Nak()
		return
	}

	_ = msg.Ack()
}
