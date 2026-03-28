// Package nats implements event publishing via NATS JetStream for incident-sla.
// [traces-to: US-INC-05.2.01]
package nats

import (
	"context"
	"encoding/json"
	"fmt"

	goNats "github.com/nats-io/nats.go"

	natspkg "github.com/motadata/platform/pkg/nats"
	"github.com/motadata/platform/pkg/tenant"
	"github.com/motadata/platform/services/incident-sla/internal/domain"
)

// Publisher publishes SLA domain events via JetStream.
type Publisher struct{ js goNats.JetStreamContext }

// NewPublisher creates a new event publisher.
func NewPublisher(js goNats.JetStreamContext) *Publisher { return &Publisher{js: js} }

func (p *Publisher) publish(ctx context.Context, subject string, payload interface{}) error {
	data, err := json.Marshal(payload)
	if err != nil { return fmt.Errorf("marshal event: %w", err) }
	msg := &goNats.Msg{Subject: subject, Data: data, Header: goNats.Header{}}
	tid, _ := tenant.FromContext(ctx)
	msg.Header.Set(natspkg.HeaderTenantID, tid)
	_, err = p.js.PublishMsg(msg)
	return err
}

func (p *Publisher) PublishTimerCreated(ctx context.Context, t *domain.SLATimer) error {
	return p.publish(ctx, natspkg.Subject(t.TenantID, "incident-sla", "timer", "event", "created"), t)
}
func (p *Publisher) PublishTimerPaused(ctx context.Context, t *domain.SLATimer) error {
	return p.publish(ctx, natspkg.Subject(t.TenantID, "incident-sla", "timer", "event", "paused"), t)
}
func (p *Publisher) PublishTimerResumed(ctx context.Context, t *domain.SLATimer) error {
	return p.publish(ctx, natspkg.Subject(t.TenantID, "incident-sla", "timer", "event", "resumed"), t)
}
func (p *Publisher) PublishTimerBreached(ctx context.Context, t *domain.SLATimer) error {
	return p.publish(ctx, natspkg.Subject(t.TenantID, "incident-sla", "timer", "event", "breached"), t)
}
func (p *Publisher) PublishTimerMet(ctx context.Context, t *domain.SLATimer) error {
	return p.publish(ctx, natspkg.Subject(t.TenantID, "incident-sla", "timer", "event", "met"), t)
}
func (p *Publisher) PublishEscalationTriggered(ctx context.Context, ruleID, levelID, incidentID, tenantID string) error {
	return p.publish(ctx, natspkg.Subject(tenantID, "incident-sla", "escalation", "event", "triggered"),
		map[string]string{"rule_id": ruleID, "level_id": levelID, "incident_id": incidentID})
}
