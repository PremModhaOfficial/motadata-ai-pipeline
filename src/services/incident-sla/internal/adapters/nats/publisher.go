// Package nats implements the NATS JetStream event publisher for incident-sla-service.
// [traces-to: scaffold]
package nats

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/google/uuid"
	sdknats "github.com/motadata/platform/pkg/sdk/nats"
)

// Publisher implements ports.EventPublisher via JetStream.
type Publisher struct {
	client *sdknats.NATSClient
}

// NewPublisher creates a new NATS event publisher.
func NewPublisher(client *sdknats.NATSClient) *Publisher {
	return &Publisher{client: client}
}

// PublishSLABreached publishes an sla.breached event.
func (p *Publisher) PublishSLABreached(ctx context.Context, tenantID string, incidentID uuid.UUID, slaType string) error {
	payload := map[string]string{"incident_id": incidentID.String(), "sla_type": slaType}
	return p.publish(ctx, tenantID, "sla", "breached", incidentID.String()+"-"+slaType, payload)
}

// PublishThresholdWarning publishes an sla.threshold-warning event.
func (p *Publisher) PublishThresholdWarning(ctx context.Context, tenantID string, incidentID uuid.UUID, slaType string, percentElapsed int) error {
	payload := map[string]any{"incident_id": incidentID.String(), "sla_type": slaType, "percent_elapsed": percentElapsed}
	return p.publish(ctx, tenantID, "sla", "threshold-warning", incidentID.String()+"-"+slaType, payload)
}

// PublishEscalationExecuted publishes an escalation.executed event.
func (p *Publisher) PublishEscalationExecuted(ctx context.Context, tenantID string, incidentID, ruleID uuid.UUID, level int) error {
	payload := map[string]any{"incident_id": incidentID.String(), "rule_id": ruleID.String(), "level": level}
	return p.publish(ctx, tenantID, "escalation", "executed", incidentID.String()+"-"+ruleID.String(), payload)
}

func (p *Publisher) publish(ctx context.Context, tenantID, entity, action, dedup string, payload any) error {
	subject := sdknats.BuildEventSubject(tenantID, "incident-sla", entity, action)
	data, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("marshal event payload: %w", err)
	}
	msgID := fmt.Sprintf("%s-%s", dedup, action)
	_, err = p.client.PublishEvent(ctx, subject, data, msgID)
	if err != nil {
		return fmt.Errorf("publish %s event: %w", action, err)
	}
	return nil
}
