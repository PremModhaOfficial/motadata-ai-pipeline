// Package nats provides NATS handler registration for the notification service.
// [traces-to: US-INC-05.4.05, US-INC-05.4.06]
package nats

import (
	"context"
	"strings"

	gonats "github.com/nats-io/nats.go"
	"github.com/vmihailenco/msgpack/v5"

	"github.com/motadata/platform/pkg/errors"
	"github.com/motadata/platform/pkg/middleware"
	natspkg "github.com/motadata/platform/pkg/nats"
	"github.com/motadata/platform/pkg/tenant"
	"github.com/motadata/platform/services/notification-service/internal/application"
)

// Handler holds references to notification application services.
type Handler struct {
	smtpSvc     *application.SMTPService
	templateSvc *application.TemplateService
	deliverySvc *application.EmailDeliveryService
}

// NewHandler creates a new NATS request handler.
func NewHandler(
	smtpSvc *application.SMTPService,
	templateSvc *application.TemplateService,
	deliverySvc *application.EmailDeliveryService,
) *Handler {
	return &Handler{smtpSvc: smtpSvc, templateSvc: templateSvc, deliverySvc: deliverySvc}
}

// RegisterAll registers NATS request handlers and JetStream event subscribers.
func (h *Handler) RegisterAll(nc *natspkg.Client, mw ...natspkg.MiddlewareFunc) error {
	subs := []struct {
		subject string
		queue   string
		handler natspkg.HandlerFunc
	}{
		// SMTP configuration
		{"tenant.*.notification.smtp.request.configure", "notif-smtp-config", h.handleSMTPConfigure},
		{"tenant.*.notification.smtp.request.get", "notif-smtp-get", h.handleSMTPGet},
		{"tenant.*.notification.smtp.request.test", "notif-smtp-test", h.handleSMTPTest},
		// Template CRUD
		{"tenant.*.notification.template.request.create", "notif-tmpl-create", h.handleTemplateCreate},
		{"tenant.*.notification.template.request.get", "notif-tmpl-get", h.handleTemplateGet},
		{"tenant.*.notification.template.request.update", "notif-tmpl-update", h.handleTemplateUpdate},
		{"tenant.*.notification.template.request.delete", "notif-tmpl-delete", h.handleTemplateDelete},
		{"tenant.*.notification.template.request.list", "notif-tmpl-list", h.handleTemplateList},
		// Email delivery
		{"tenant.*.notification.email.request.send", "notif-email-send", h.handleEmailSend},
	}
	for _, s := range subs {
		handler := middleware.Chain(s.handler, mw...)
		if _, err := nc.QueueSubscribe(s.subject, s.queue, handler); err != nil {
			return err
		}
	}

	// JetStream event subscribers (CSC-001, CSC-005/006, CSC-008)
	eventSubs := []struct {
		subject string
		queue   string
		handler natspkg.JetStreamHandlerFunc
	}{
		{"tenant.*.identity.user.event.password_reset_requested", "notif-pw-reset", h.handlePasswordResetEvent},
		{"tenant.*.incident.watcher.event.notification_requested", "notif-watcher", h.handleWatcherNotificationEvent},
		{"tenant.*.sla.escalation.event.triggered", "notif-escalation", h.handleEscalationEvent},
	}
	for _, es := range eventSubs {
		if _, err := nc.JetStreamQueueSubscribe(es.subject, es.queue, es.handler); err != nil {
			return err
		}
	}
	return nil
}

// handleSMTPConfigure creates or updates SMTP configuration.
func (h *Handler) handleSMTPConfigure(ctx context.Context, msg *gonats.Msg) {
	tenantID := extractTenantID(msg, ctx)
	data, err := decodePayload(msg)
	if err != nil {
		respondErr(msg, err)
		return
	}
	result, err := h.smtpSvc.Configure(ctx, tenantID, data)
	if err != nil {
		respondErr(msg, err)
		return
	}
	_ = natspkg.RespondSuccess(msg, result)
}

// handleSMTPGet retrieves SMTP configuration for the tenant.
func (h *Handler) handleSMTPGet(ctx context.Context, msg *gonats.Msg) {
	tenantID := extractTenantID(msg, ctx)
	result, err := h.smtpSvc.Get(ctx, tenantID)
	if err != nil {
		respondErr(msg, err)
		return
	}
	_ = natspkg.RespondSuccess(msg, result)
}

// handleSMTPTest tests SMTP connectivity with provided settings.
func (h *Handler) handleSMTPTest(ctx context.Context, msg *gonats.Msg) {
	data, err := decodePayload(msg)
	if err != nil {
		respondErr(msg, err)
		return
	}
	// Use a concrete SMTPSender for the test — the deliverySvc has one injected
	smtpSender := h.deliverySvc.Sender()
	if err := h.smtpSvc.TestSMTP(ctx, smtpSender, data); err != nil {
		respondErr(msg, err)
		return
	}
	_ = natspkg.RespondSuccess(msg, map[string]bool{"success": true})
}

// handleTemplateCreate creates an email template.
func (h *Handler) handleTemplateCreate(ctx context.Context, msg *gonats.Msg) {
	tenantID := extractTenantID(msg, ctx)
	data, err := decodePayload(msg)
	if err != nil {
		respondErr(msg, err)
		return
	}
	result, err := h.templateSvc.Create(ctx, tenantID, data)
	if err != nil {
		respondErr(msg, err)
		return
	}
	_ = natspkg.RespondSuccess(msg, result)
}

// handleTemplateGet retrieves an email template by ID.
func (h *Handler) handleTemplateGet(ctx context.Context, msg *gonats.Msg) {
	tenantID := extractTenantID(msg, ctx)
	data, err := decodePayload(msg)
	if err != nil {
		respondErr(msg, err)
		return
	}
	templateID, _ := data["id"].(string)
	result, err := h.templateSvc.Get(ctx, tenantID, templateID)
	if err != nil {
		respondErr(msg, err)
		return
	}
	_ = natspkg.RespondSuccess(msg, result)
}

// handleTemplateUpdate modifies an email template.
func (h *Handler) handleTemplateUpdate(ctx context.Context, msg *gonats.Msg) {
	tenantID := extractTenantID(msg, ctx)
	data, err := decodePayload(msg)
	if err != nil {
		respondErr(msg, err)
		return
	}
	templateID, _ := data["id"].(string)
	delete(data, "id")
	result, err := h.templateSvc.Update(ctx, tenantID, templateID, data)
	if err != nil {
		respondErr(msg, err)
		return
	}
	_ = natspkg.RespondSuccess(msg, result)
}

// handleTemplateDelete removes an email template.
func (h *Handler) handleTemplateDelete(ctx context.Context, msg *gonats.Msg) {
	tenantID := extractTenantID(msg, ctx)
	data, err := decodePayload(msg)
	if err != nil {
		respondErr(msg, err)
		return
	}
	templateID, _ := data["id"].(string)
	if err := h.templateSvc.Delete(ctx, tenantID, templateID); err != nil {
		respondErr(msg, err)
		return
	}
	_ = natspkg.RespondSuccess(msg, map[string]bool{"deleted": true})
}

// handleTemplateList returns paginated email templates.
func (h *Handler) handleTemplateList(ctx context.Context, msg *gonats.Msg) {
	tenantID := extractTenantID(msg, ctx)
	data, _ := decodePayload(msg)
	page := toIntFromPayload(data["page"])
	pageSize := toIntFromPayload(data["page_size"])
	if page < 1 {
		page = 1
	}
	if pageSize < 1 {
		pageSize = 20
	}
	result, err := h.templateSvc.List(ctx, tenantID, page, pageSize)
	if err != nil {
		respondErr(msg, err)
		return
	}
	_ = natspkg.RespondSuccess(msg, result)
}

// handleEmailSend sends an email.
func (h *Handler) handleEmailSend(ctx context.Context, msg *gonats.Msg) {
	tenantID := extractTenantID(msg, ctx)
	data, err := decodePayload(msg)
	if err != nil {
		respondErr(msg, err)
		return
	}
	result, err := h.deliverySvc.Send(ctx, tenantID, data)
	if err != nil {
		respondErr(msg, err)
		return
	}
	_ = natspkg.RespondSuccess(msg, result)
}

// handlePasswordResetEvent processes password reset events (CSC-001).
func (h *Handler) handlePasswordResetEvent(ctx context.Context, msg *gonats.Msg) error {
	return h.deliverySvc.HandlePasswordResetEvent(ctx, msg.Data)
}

// handleWatcherNotificationEvent processes watcher notification events (CSC-005/006).
func (h *Handler) handleWatcherNotificationEvent(ctx context.Context, msg *gonats.Msg) error {
	return h.deliverySvc.HandleWatcherNotification(ctx, msg.Data)
}

// handleEscalationEvent processes escalation triggered events (CSC-008).
func (h *Handler) handleEscalationEvent(ctx context.Context, msg *gonats.Msg) error {
	return h.deliverySvc.HandleEscalationEvent(ctx, msg.Data)
}

// extractTenantID pulls tenant_id from context or NATS subject.
func extractTenantID(msg *gonats.Msg, ctx context.Context) string {
	if tc, ok := tenant.FromContext(ctx); ok && tc.TenantID != "" {
		return tc.TenantID
	}
	parts := strings.Split(msg.Subject, ".")
	if len(parts) > 1 {
		return parts[1]
	}
	return ""
}

func respondErr(msg *gonats.Msg, err error) {
	appErr, ok := err.(*errors.AppError)
	if !ok {
		appErr = errors.ErrInternal.WithCause(err)
	}
	natspkg.RespondError(msg, &natspkg.NATSError{Code: appErr.Code, Message: appErr.Message})
}

func decodePayload(msg *gonats.Msg) (map[string]interface{}, error) {
	var data map[string]interface{}
	if len(msg.Data) > 0 {
		if err := msgpack.Unmarshal(msg.Data, &data); err != nil {
			return nil, err
		}
	}
	if data == nil {
		data = make(map[string]interface{})
	}
	return data, nil
}

func toIntFromPayload(v interface{}) int {
	switch n := v.(type) {
	case int:
		return n
	case int8:
		return int(n)
	case int16:
		return int(n)
	case int32:
		return int(n)
	case int64:
		return int(n)
	case uint8:
		return int(n)
	case uint16:
		return int(n)
	case uint32:
		return int(n)
	case uint64:
		return int(n)
	case float64:
		return int(n)
	default:
		return 0
	}
}
