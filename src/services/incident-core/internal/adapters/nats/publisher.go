// Package nats implements event publishing via NATS JetStream.
// [traces-to: US-INC-01.1.01]
package nats

import (
	"context"
	"encoding/json"
	"fmt"

	goNats "github.com/nats-io/nats.go"

	natspkg "github.com/motadata/platform/pkg/nats"
	"github.com/motadata/platform/pkg/tenant"
	"github.com/motadata/platform/services/incident-core/internal/domain"
)

// Publisher publishes incident domain events via JetStream.
type Publisher struct {
	js goNats.JetStreamContext
}

// NewPublisher creates a new event publisher.
func NewPublisher(js goNats.JetStreamContext) *Publisher {
	return &Publisher{js: js}
}

func (p *Publisher) publish(ctx context.Context, subject string, payload interface{}) error {
	data, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("marshal event: %w", err)
	}
	msg := &goNats.Msg{
		Subject: subject,
		Data:    data,
		Header:  goNats.Header{},
	}
	tid, _ := tenant.FromContext(ctx)
	msg.Header.Set(natspkg.HeaderTenantID, tid)
	msg.Header.Set(natspkg.HeaderUserID, tenant.UserIDFromContext(ctx))
	msg.Header.Set(natspkg.HeaderRequestID, tenant.RequestIDFromContext(ctx))

	_, err = p.js.PublishMsg(msg)
	return err
}

// PublishIncidentCreated publishes an incident.created event.
func (p *Publisher) PublishIncidentCreated(ctx context.Context, incident *domain.Incident) error {
	subject := natspkg.Subject(incident.TenantID, "incident-core", "incident", "event", "created")
	return p.publish(ctx, subject, incident)
}

// PublishIncidentUpdated publishes an incident.updated event.
func (p *Publisher) PublishIncidentUpdated(ctx context.Context, incident *domain.Incident, changes map[string]interface{}) error {
	subject := natspkg.Subject(incident.TenantID, "incident-core", "incident", "event", "updated")
	return p.publish(ctx, subject, map[string]interface{}{
		"incident": incident,
		"changes":  changes,
	})
}

// PublishIncidentStatusChanged publishes an incident.status-changed event.
func (p *Publisher) PublishIncidentStatusChanged(ctx context.Context, incident *domain.Incident, oldStatus, newStatus domain.IncidentStatus) error {
	subject := natspkg.Subject(incident.TenantID, "incident-core", "incident", "event", "status-changed")
	return p.publish(ctx, subject, map[string]interface{}{
		"incident":   incident,
		"old_status": string(oldStatus),
		"new_status": string(newStatus),
	})
}

// PublishIncidentAssigned publishes an incident.assigned event.
func (p *Publisher) PublishIncidentAssigned(ctx context.Context, incident *domain.Incident, assigneeID string) error {
	subject := natspkg.Subject(incident.TenantID, "incident-core", "incident", "event", "assigned")
	return p.publish(ctx, subject, map[string]interface{}{
		"incident":    incident,
		"assignee_id": assigneeID,
	})
}

// PublishIncidentDeleted publishes an incident.deleted event.
func (p *Publisher) PublishIncidentDeleted(ctx context.Context, incidentID, tenantID string) error {
	subject := natspkg.Subject(tenantID, "incident-core", "incident", "event", "deleted")
	return p.publish(ctx, subject, map[string]interface{}{
		"incident_id": incidentID,
		"tenant_id":   tenantID,
	})
}
