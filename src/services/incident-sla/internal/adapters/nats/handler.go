// Package nats implements NATS request handlers for incident-sla.
// [traces-to: US-INC-05.0.01, US-INC-05.1.01, US-INC-05.2.01, US-INC-05.3.01]
package nats

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/nats-io/nats.go"

	"github.com/motadata/platform/pkg/middleware"
	"github.com/motadata/platform/pkg/response"
	"github.com/motadata/platform/services/incident-sla/internal/application"
	"github.com/motadata/platform/services/incident-sla/internal/domain"
)

// Handler registers NATS request handlers for incident-sla.
type Handler struct {
	bhSvc     *application.BusinessHoursService
	targetSvc *application.SLATargetService
	timerSvc  *application.SLATimerService
	escSvc    *application.EscalationService
}

// NewHandler creates a new NATS handler.
func NewHandler(bhSvc *application.BusinessHoursService, targetSvc *application.SLATargetService, timerSvc *application.SLATimerService, escSvc *application.EscalationService) *Handler {
	return &Handler{bhSvc: bhSvc, targetSvc: targetSvc, timerSvc: timerSvc, escSvc: escSvc}
}

// RegisterSubscriptions registers all NATS queue subscriptions.
func (h *Handler) RegisterSubscriptions(nc *nats.Conn) error {
	handlers := map[string]middleware.HandlerFunc{
		"tenant.*.incident-sla.schedule.request.create": h.handleScheduleCreate,
		"tenant.*.incident-sla.schedule.request.list":   h.handleScheduleList,
		"tenant.*.incident-sla.target.request.create":   h.handleTargetCreate,
		"tenant.*.incident-sla.target.request.update":   h.handleTargetUpdate,
		"tenant.*.incident-sla.target.request.list":     h.handleTargetList,
		"tenant.*.incident-sla.timer.request.status":    h.handleTimerStatus,
		"tenant.*.incident-sla.rule.request.create":     h.handleRuleCreate,
		"tenant.*.incident-sla.rule.request.update":     h.handleRuleUpdate,
		"tenant.*.incident-sla.rule.request.list":       h.handleRuleList,
	}
	for subject, handler := range handlers {
		wrapped := middleware.Chain(handler, middleware.OTel("incident-sla"), middleware.Tenant(), middleware.Auth())
		if _, err := nc.QueueSubscribe(subject, "incident-sla-"+subject, wrapped); err != nil {
			return fmt.Errorf("subscribe %s: %w", subject, err)
		}
	}
	return nil
}

// RegisterEventSubscriptions registers JetStream event subscribers.
func (h *Handler) RegisterEventSubscriptions(nc *nats.Conn, js nats.JetStreamContext) error {
	// Listen for incident-core events to create/manage timers
	eventHandlers := map[string]middleware.HandlerFunc{
		"tenant.*.incident-core.incident.event.created":        h.handleIncidentCreated,
		"tenant.*.incident-core.incident.event.status-changed": h.handleIncidentStatusChanged,
		"tenant.*.incident-core.incident.event.assigned":       h.handleIncidentAssigned,
	}
	for subject, handler := range eventHandlers {
		wrapped := middleware.Chain(handler, middleware.OTel("incident-sla"), middleware.Tenant())
		if _, err := js.QueueSubscribe(subject, "incident-sla-events", wrapped, nats.DeliverNew()); err != nil {
			return fmt.Errorf("subscribe event %s: %w", subject, err)
		}
	}
	return nil
}

func (h *Handler) handleScheduleCreate(ctx context.Context, msg *nats.Msg) error {
	var req struct{ Body json.RawMessage `json:"body"` }
	if err := json.Unmarshal(msg.Data, &req); err != nil { return fmt.Errorf("unmarshal: %w", err) }
	var sched domain.BusinessHoursSchedule
	if err := json.Unmarshal(req.Body, &sched); err != nil { return fmt.Errorf("unmarshal body: %w", err) }
	result, err := h.bhSvc.Create(ctx, &sched)
	if err != nil { return err }
	return response.ReplyCreated(msg, result)
}

func (h *Handler) handleScheduleList(ctx context.Context, msg *nats.Msg) error {
	items, err := h.bhSvc.List(ctx)
	if err != nil { return err }
	return response.Reply(msg, items)
}

func (h *Handler) handleTargetCreate(ctx context.Context, msg *nats.Msg) error {
	var req struct{ Body json.RawMessage `json:"body"` }
	if err := json.Unmarshal(msg.Data, &req); err != nil { return fmt.Errorf("unmarshal: %w", err) }
	var target domain.SLATarget
	if err := json.Unmarshal(req.Body, &target); err != nil { return fmt.Errorf("unmarshal body: %w", err) }
	result, err := h.targetSvc.Create(ctx, &target)
	if err != nil { return err }
	return response.ReplyCreated(msg, result)
}

func (h *Handler) handleTargetUpdate(ctx context.Context, msg *nats.Msg) error {
	var req struct { Body json.RawMessage `json:"body"`; PathParams map[string]string `json:"path_params"` }
	if err := json.Unmarshal(msg.Data, &req); err != nil { return fmt.Errorf("unmarshal: %w", err) }
	var target domain.SLATarget
	if err := json.Unmarshal(req.Body, &target); err != nil { return fmt.Errorf("unmarshal body: %w", err) }
	result, err := h.targetSvc.Update(ctx, req.PathParams["targetId"], &target)
	if err != nil { return err }
	return response.Reply(msg, result)
}

func (h *Handler) handleTargetList(ctx context.Context, msg *nats.Msg) error {
	items, err := h.targetSvc.List(ctx)
	if err != nil { return err }
	return response.Reply(msg, items)
}

func (h *Handler) handleTimerStatus(ctx context.Context, msg *nats.Msg) error {
	var req struct{ PathParams map[string]string `json:"path_params"` }
	if err := json.Unmarshal(msg.Data, &req); err != nil { return fmt.Errorf("unmarshal: %w", err) }
	statuses, err := h.timerSvc.GetTimerStatus(ctx, req.PathParams["incidentId"])
	if err != nil { return err }
	return response.Reply(msg, statuses)
}

func (h *Handler) handleRuleCreate(ctx context.Context, msg *nats.Msg) error {
	var req struct{ Body json.RawMessage `json:"body"` }
	if err := json.Unmarshal(msg.Data, &req); err != nil { return fmt.Errorf("unmarshal: %w", err) }
	var rule domain.EscalationRule
	if err := json.Unmarshal(req.Body, &rule); err != nil { return fmt.Errorf("unmarshal body: %w", err) }
	result, err := h.escSvc.CreateRule(ctx, &rule)
	if err != nil { return err }
	return response.ReplyCreated(msg, result)
}

func (h *Handler) handleRuleUpdate(ctx context.Context, msg *nats.Msg) error {
	var req struct { Body json.RawMessage `json:"body"`; PathParams map[string]string `json:"path_params"` }
	if err := json.Unmarshal(msg.Data, &req); err != nil { return fmt.Errorf("unmarshal: %w", err) }
	var updates map[string]interface{}
	if err := json.Unmarshal(req.Body, &updates); err != nil { return fmt.Errorf("unmarshal body: %w", err) }
	result, err := h.escSvc.UpdateRule(ctx, req.PathParams["ruleId"], updates)
	if err != nil { return err }
	return response.Reply(msg, result)
}

func (h *Handler) handleRuleList(ctx context.Context, msg *nats.Msg) error {
	rules, err := h.escSvc.ListRules(ctx)
	if err != nil { return err }
	return response.Reply(msg, rules)
}

func (h *Handler) handleIncidentCreated(ctx context.Context, msg *nats.Msg) error {
	var event struct{ Priority string `json:"priority"` ; ID string `json:"id"` }
	if err := json.Unmarshal(msg.Data, &event); err != nil { return fmt.Errorf("unmarshal event: %w", err) }
	return h.timerSvc.CreateTimers(ctx, event.ID, domain.Priority(event.Priority))
}

func (h *Handler) handleIncidentStatusChanged(ctx context.Context, msg *nats.Msg) error {
	var event struct { Incident struct{ ID string `json:"id"` } `json:"incident"`; NewStatus string `json:"new_status"` }
	if err := json.Unmarshal(msg.Data, &event); err != nil { return fmt.Errorf("unmarshal event: %w", err) }
	switch event.NewStatus {
	case "pending":
		return h.timerSvc.PauseTimers(ctx, event.Incident.ID)
	case "in_progress":
		return h.timerSvc.ResumeTimers(ctx, event.Incident.ID)
	case "resolved":
		return h.timerSvc.MarkMet(ctx, event.Incident.ID, domain.TimerResolution)
	}
	return nil
}

func (h *Handler) handleIncidentAssigned(ctx context.Context, msg *nats.Msg) error {
	var event struct { Incident struct{ ID string `json:"id"` } `json:"incident"` }
	if err := json.Unmarshal(msg.Data, &event); err != nil { return fmt.Errorf("unmarshal event: %w", err) }
	return h.timerSvc.MarkMet(ctx, event.Incident.ID, domain.TimerResponse)
}
