// Package nats provides NATS request handler registration for the SLA service.
// [traces-to: US-INC-05.0.01, US-INC-05.0.02, US-INC-05.0.03, US-INC-05.0.04]
// [traces-to: US-INC-05.0.05, US-INC-05.0.06]
// [traces-to: US-INC-05.1.01, US-INC-05.1.02, US-INC-05.1.03, US-INC-05.1.04]
// [traces-to: US-INC-05.1.05, US-INC-05.1.06]
// [traces-to: US-INC-05.3.01, US-INC-05.3.06, US-INC-05.3.07, US-INC-05.3.08]
// [traces-to: US-INC-05.3.09]
// [traces-to: US-INC-05.2.01, US-INC-05.2.04, US-INC-05.2.05, US-INC-05.2.09]
// [traces-to: US-INC-05.4.01, US-INC-05.4.05, US-INC-05.4.06]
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
	"github.com/motadata/platform/services/sla-service/internal/application"
)

// Handler holds references to SLA application services.
type Handler struct {
	bhSvc         *application.BusinessHoursService
	policySvc     *application.SLAPolicyService
	timerSvc      *application.SLATimerService
	escalationSvc *application.EscalationService
	timerRuntime  *application.TimerRuntimeService
}

// NewHandler creates a new NATS request handler.
func NewHandler(
	bhSvc *application.BusinessHoursService,
	policySvc *application.SLAPolicyService,
	timerSvc *application.SLATimerService,
	escalationSvc *application.EscalationService,
	timerRuntime *application.TimerRuntimeService,
) *Handler {
	return &Handler{
		bhSvc:         bhSvc,
		policySvc:     policySvc,
		timerSvc:      timerSvc,
		escalationSvc: escalationSvc,
		timerRuntime:  timerRuntime,
	}
}

// RegisterAll registers NATS request handlers and JetStream event subscribers.
func (h *Handler) RegisterAll(nc *natspkg.Client, mw ...natspkg.MiddlewareFunc) error {
	subs := []struct {
		subject string
		queue   string
		handler natspkg.HandlerFunc
	}{
		// Business Hours
		{"tenant.*.sla.businesshours.request.create", "sla-bh-create", h.handleBHCreate},
		{"tenant.*.sla.businesshours.request.get", "sla-bh-get", h.handleBHGet},
		{"tenant.*.sla.businesshours.request.update", "sla-bh-update", h.handleBHUpdate},
		{"tenant.*.sla.businesshours.request.delete", "sla-bh-delete", h.handleBHDelete},
		{"tenant.*.sla.businesshours.request.list", "sla-bh-list", h.handleBHList},
		{"tenant.*.sla.holiday.request.create", "sla-holiday-create", h.handleHolidayCreate},
		{"tenant.*.sla.holiday.request.list", "sla-holiday-list", h.handleHolidayList},
		// SLA Policy
		{"tenant.*.sla.policy.request.create", "sla-policy-create", h.handlePolicyCreate},
		{"tenant.*.sla.policy.request.get", "sla-policy-get", h.handlePolicyGet},
		{"tenant.*.sla.policy.request.update", "sla-policy-update", h.handlePolicyUpdate},
		{"tenant.*.sla.policy.request.delete", "sla-policy-delete", h.handlePolicyDelete},
		{"tenant.*.sla.policy.request.list", "sla-policy-list", h.handlePolicyList},
		{"tenant.*.sla.policy.request.default", "sla-policy-default", h.handlePolicyGetDefault},
		// SLA Targets
		{"tenant.*.sla.target.request.set", "sla-target-set", h.handleTargetSet},
		{"tenant.*.sla.target.request.list", "sla-target-list", h.handleTargetList},
		// Escalation Rules
		{"tenant.*.sla.escalation.request.create", "sla-esc-create", h.handleEscCreate},
		{"tenant.*.sla.escalation.request.get", "sla-esc-get", h.handleEscGet},
		{"tenant.*.sla.escalation.request.update", "sla-esc-update", h.handleEscUpdate},
		{"tenant.*.sla.escalation.request.delete", "sla-esc-delete", h.handleEscDelete},
		{"tenant.*.sla.escalation.request.list", "sla-esc-list", h.handleEscList},
		{"tenant.*.sla.escalation.request.activate", "sla-esc-activate", h.handleEscActivate},
		{"tenant.*.sla.escalation.request.deactivate", "sla-esc-deactivate", h.handleEscDeactivate},
		{"tenant.*.sla.escalation.request.reorder", "sla-esc-reorder", h.handleEscReorder},
		// Timer
		{"tenant.*.sla.timer.request.status", "sla-timer-status", h.handleTimerStatus},
	}

	for _, s := range subs {
		handler := middleware.Chain(s.handler, mw...)
		if _, err := nc.QueueSubscribe(s.subject, s.queue, handler); err != nil {
			return err
		}
	}

	// JetStream event subscribers for incident events (CSC-002, CSC-003, CSC-004, CSC-007)
	eventSubs := []struct {
		subject string
		queue   string
		handler natspkg.JetStreamHandlerFunc
	}{
		{"tenant.*.incident.incident.event.created", "sla-incident-created", h.handleIncidentCreated},
		{"tenant.*.incident.incident.event.status_changed", "sla-incident-status", h.handleIncidentStatusChanged},
		{"tenant.*.incident.incident.event.assigned", "sla-incident-assigned", h.handleIncidentAssigned},
		{"tenant.*.incident.incident.event.resolved", "sla-incident-resolved", h.handleIncidentResolved},
	}
	for _, es := range eventSubs {
		if _, err := nc.JetStreamQueueSubscribe(es.subject, es.queue, es.handler); err != nil {
			return err
		}
	}
	return nil
}

// handleIncidentCreated processes incident created events to start SLA timers (CSC-002).
func (h *Handler) handleIncidentCreated(ctx context.Context, msg *gonats.Msg) error {
	if h.timerRuntime == nil {
		return nil
	}
	return h.timerRuntime.HandleIncidentCreated(ctx, msg.Data)
}

// handleIncidentStatusChanged processes status change events (CSC-004).
func (h *Handler) handleIncidentStatusChanged(ctx context.Context, msg *gonats.Msg) error {
	if h.timerRuntime == nil {
		return nil
	}
	return h.timerRuntime.HandleStatusChanged(ctx, msg.Data)
}

// handleIncidentAssigned processes incident assignment events (CSC-003).
func (h *Handler) handleIncidentAssigned(_ context.Context, _ *gonats.Msg) error {
	// Assignment updates timer context (future use for escalation recipient)
	return nil
}

// handleIncidentResolved processes incident resolved events (CSC-007).
func (h *Handler) handleIncidentResolved(ctx context.Context, msg *gonats.Msg) error {
	if h.timerRuntime == nil {
		return nil
	}
	return h.timerRuntime.HandleIncidentResolved(ctx, msg.Data)
}

// extractTenantID pulls tenant_id from the NATS subject (second token).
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
