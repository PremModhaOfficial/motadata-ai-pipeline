// Package nats implements event publishing via NATS JetStream for incident-collab.
// [traces-to: US-INC-04.1.01]
package nats

import (
	"context"
	"encoding/json"
	"fmt"

	goNats "github.com/nats-io/nats.go"

	natspkg "github.com/motadata/platform/pkg/nats"
	"github.com/motadata/platform/pkg/tenant"
	"github.com/motadata/platform/services/incident-collab/internal/domain"
)

// Publisher publishes collab domain events via JetStream.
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

func (p *Publisher) PublishConversationAdded(ctx context.Context, e *domain.ConversationEntry) error {
	return p.publish(ctx, natspkg.Subject(e.TenantID, "incident-collab", "conversation", "event", "added"), e)
}
func (p *Publisher) PublishConversationUpdated(ctx context.Context, e *domain.ConversationEntry) error {
	return p.publish(ctx, natspkg.Subject(e.TenantID, "incident-collab", "conversation", "event", "updated"), e)
}
func (p *Publisher) PublishConversationDeleted(ctx context.Context, id, incidentID, tenantID string) error {
	return p.publish(ctx, natspkg.Subject(tenantID, "incident-collab", "conversation", "event", "deleted"), map[string]string{"id": id, "incident_id": incidentID})
}
func (p *Publisher) PublishWorklogAdded(ctx context.Context, e *domain.WorklogEntry) error {
	return p.publish(ctx, natspkg.Subject(e.TenantID, "incident-collab", "worklog", "event", "added"), e)
}
func (p *Publisher) PublishWorklogUpdated(ctx context.Context, e *domain.WorklogEntry) error {
	return p.publish(ctx, natspkg.Subject(e.TenantID, "incident-collab", "worklog", "event", "updated"), e)
}
func (p *Publisher) PublishWorklogDeleted(ctx context.Context, id, incidentID, tenantID string) error {
	return p.publish(ctx, natspkg.Subject(tenantID, "incident-collab", "worklog", "event", "deleted"), map[string]string{"id": id, "incident_id": incidentID})
}
func (p *Publisher) PublishWatcherAdded(ctx context.Context, w *domain.Watcher) error {
	return p.publish(ctx, natspkg.Subject(w.TenantID, "incident-collab", "watcher", "event", "added"), w)
}
func (p *Publisher) PublishWatcherRemoved(ctx context.Context, incidentID, userID, tenantID string) error {
	return p.publish(ctx, natspkg.Subject(tenantID, "incident-collab", "watcher", "event", "removed"), map[string]string{"incident_id": incidentID, "user_id": userID})
}
func (p *Publisher) PublishTaskCreated(ctx context.Context, t *domain.Task) error {
	return p.publish(ctx, natspkg.Subject(t.TenantID, "incident-collab", "task", "event", "created"), t)
}
func (p *Publisher) PublishTaskUpdated(ctx context.Context, t *domain.Task) error {
	return p.publish(ctx, natspkg.Subject(t.TenantID, "incident-collab", "task", "event", "updated"), t)
}
func (p *Publisher) PublishTaskDeleted(ctx context.Context, id, incidentID, tenantID string) error {
	return p.publish(ctx, natspkg.Subject(tenantID, "incident-collab", "task", "event", "deleted"), map[string]string{"id": id, "incident_id": incidentID})
}
func (p *Publisher) PublishTaskTransitioned(ctx context.Context, t *domain.Task, old, new domain.TaskStatus) error {
	return p.publish(ctx, natspkg.Subject(t.TenantID, "incident-collab", "task", "event", "transitioned"), map[string]interface{}{"task": t, "old_status": string(old), "new_status": string(new)})
}
