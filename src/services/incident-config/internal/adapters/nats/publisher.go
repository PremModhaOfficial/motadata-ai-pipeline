// Package nats implements event publishing via NATS JetStream for incident-config.
// [traces-to: US-INC-02.1.01]
package nats

import (
	"context"
	"encoding/json"
	"fmt"

	goNats "github.com/nats-io/nats.go"

	natspkg "github.com/motadata/platform/pkg/nats"
	"github.com/motadata/platform/pkg/tenant"
	"github.com/motadata/platform/services/incident-config/internal/domain"
)

// Publisher publishes config domain events via JetStream.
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
	msg := &goNats.Msg{Subject: subject, Data: data, Header: goNats.Header{}}
	tid, _ := tenant.FromContext(ctx)
	msg.Header.Set(natspkg.HeaderTenantID, tid)
	msg.Header.Set(natspkg.HeaderUserID, tenant.UserIDFromContext(ctx))
	msg.Header.Set(natspkg.HeaderRequestID, tenant.RequestIDFromContext(ctx))
	_, err = p.js.PublishMsg(msg)
	return err
}

func (p *Publisher) PublishCategoryCreated(ctx context.Context, node *domain.CategoryNode) error {
	return p.publish(ctx, natspkg.Subject(node.TenantID, "incident-config", "category", "event", "created"), node)
}

func (p *Publisher) PublishCategoryUpdated(ctx context.Context, node *domain.CategoryNode) error {
	return p.publish(ctx, natspkg.Subject(node.TenantID, "incident-config", "category", "event", "updated"), node)
}

func (p *Publisher) PublishCategoryArchived(ctx context.Context, id, tenantID string) error {
	return p.publish(ctx, natspkg.Subject(tenantID, "incident-config", "category", "event", "archived"), map[string]string{"id": id})
}

func (p *Publisher) PublishFieldCreated(ctx context.Context, def *domain.CustomFieldDefinition) error {
	return p.publish(ctx, natspkg.Subject(def.TenantID, "incident-config", "custom-field", "event", "created"), def)
}

func (p *Publisher) PublishFieldUpdated(ctx context.Context, def *domain.CustomFieldDefinition) error {
	return p.publish(ctx, natspkg.Subject(def.TenantID, "incident-config", "custom-field", "event", "updated"), def)
}

func (p *Publisher) PublishFieldDeactivated(ctx context.Context, id, tenantID string) error {
	return p.publish(ctx, natspkg.Subject(tenantID, "incident-config", "custom-field", "event", "deactivated"), map[string]string{"id": id})
}

func (p *Publisher) PublishSettingChanged(ctx context.Context, key, value, tenantID string) error {
	return p.publish(ctx, natspkg.Subject(tenantID, "incident-config", "setting", "event", "changed"), map[string]string{"key": key, "value": value})
}
