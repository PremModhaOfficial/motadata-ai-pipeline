// Package nats implements NATS request handlers for incident-sla-service.
// [traces-to: US-INC-05.0.01]
// [traces-to: US-INC-05.0.02]
// [traces-to: US-INC-05.0.03]
// [traces-to: US-INC-05.0.04]
// [traces-to: US-INC-05.0.05]
// [traces-to: US-INC-05.0.06]
// [traces-to: US-INC-05.1.05]
// [traces-to: US-INC-05.3.01]
// [traces-to: US-INC-05.3.09]
package nats

import (
	"errors"
	"log/slog"

	"github.com/nats-io/nats.go"

	sdknats "github.com/motadata/platform/pkg/sdk/nats"
	"github.com/motadata/platform/services/incident-sla/internal/application"
)

var errMissingTenant = errors.New("missing tenant context")

// Handler holds all NATS RPC handlers for incident-sla-service.
type Handler struct {
	client     *sdknats.NATSClient
	bh         *application.BusinessHoursAppService
	targets    *application.SLATargetAppService
	timers     *application.SLATimerAppService
	escalation *application.EscalationRuleAppService
}

// NewHandler creates a new NATS Handler.
func NewHandler(
	client *sdknats.NATSClient,
	bh *application.BusinessHoursAppService,
	targets *application.SLATargetAppService,
	timers *application.SLATimerAppService,
	escalation *application.EscalationRuleAppService,
) *Handler {
	return &Handler{client: client, bh: bh, targets: targets, timers: timers, escalation: escalation}
}

// RegisterAll registers all NATS queue subscriptions for RPC handlers.
func (h *Handler) RegisterAll() error {
	subs := []struct {
		subject string
		queue   string
		handler nats.MsgHandler
	}{
		{"tenant.*.incident-sla.business-hours.request.create", "sla-bh-create", h.handleCreateBH},
		{"tenant.*.incident-sla.business-hours.request.get", "sla-bh-get", h.handleGetBH},
		{"tenant.*.incident-sla.business-hours.request.update", "sla-bh-update", h.handleUpdateBH},
		{"tenant.*.incident-sla.business-hours.request.delete", "sla-bh-delete", h.handleDeleteBH},
		{"tenant.*.incident-sla.business-hours.request.list", "sla-bh-list", h.handleListBH},
		{"tenant.*.incident-sla.holiday.request.create", "sla-holiday-create", h.handleCreateHoliday},
		{"tenant.*.incident-sla.holiday.request.delete", "sla-holiday-delete", h.handleDeleteHoliday},
		{"tenant.*.incident-sla.holiday.request.list", "sla-holiday-list", h.handleListHolidays},
		{"tenant.*.incident-sla.sla-target.request.create", "sla-target-create", h.handleCreateTarget},
		{"tenant.*.incident-sla.sla-target.request.get", "sla-target-get", h.handleGetTarget},
		{"tenant.*.incident-sla.sla-target.request.update", "sla-target-update", h.handleUpdateTarget},
		{"tenant.*.incident-sla.sla-target.request.list", "sla-target-list", h.handleListTargets},
		{"tenant.*.incident-sla.sla-timer.request.get", "sla-timer-get", h.handleGetTimer},
		{"tenant.*.incident-sla.escalation-rule.request.create", "sla-esc-create", h.handleCreateEscRule},
		{"tenant.*.incident-sla.escalation-rule.request.get", "sla-esc-get", h.handleGetEscRule},
		{"tenant.*.incident-sla.escalation-rule.request.update", "sla-esc-update", h.handleUpdateEscRule},
		{"tenant.*.incident-sla.escalation-rule.request.delete", "sla-esc-delete", h.handleDeleteEscRule},
		{"tenant.*.incident-sla.escalation-rule.request.list", "sla-esc-list", h.handleListEscRules},
	}

	for _, s := range subs {
		if _, err := h.client.QueueSubscribeRequest(s.subject, s.queue, s.handler); err != nil {
			return err
		}
	}
	return nil
}

// respond sends a response back to the requester, logging any error.
func respond(msg *nats.Msg, data []byte) {
	if err := msg.Respond(data); err != nil {
		slog.Error("failed to respond", "error", err)
	}
}

// extractContext extracts tenant context from NATS message headers.
func extractContext(msg *nats.Msg) (tenantID, schemaName, userID string) {
	tc, err := sdknats.ExtractHeaders(msg)
	if err != nil {
		return "", "", ""
	}
	return tc.TenantID, tc.SchemaName, tc.UserID
}
