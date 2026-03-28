// Package nats implements NATS request handlers for incident-core.
// [traces-to: US-INC-01.1.01]
package nats

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/nats-io/nats.go"

	"github.com/motadata/platform/pkg/middleware"
	"github.com/motadata/platform/pkg/response"
	"github.com/motadata/platform/pkg/tenant"
	"github.com/motadata/platform/services/incident-core/internal/application"
	"github.com/motadata/platform/services/incident-core/internal/domain"
	"github.com/motadata/platform/services/incident-core/internal/ports"
)

// Handler registers NATS request handlers for incident operations.
type Handler struct {
	svc *application.IncidentService
}

// NewHandler creates a new NATS handler.
func NewHandler(svc *application.IncidentService) *Handler {
	return &Handler{svc: svc}
}

// RegisterSubscriptions registers all NATS queue subscriptions for incident-core.
// Uses QueueSubscribe for load balancing across replicas.
func (h *Handler) RegisterSubscriptions(nc *nats.Conn) error {
	handlers := map[string]middleware.HandlerFunc{
		"tenant.*.incident-core.incident.request.create":        h.handleCreate,
		"tenant.*.incident-core.incident.request.get":           h.handleGet,
		"tenant.*.incident-core.incident.request.update":        h.handleUpdate,
		"tenant.*.incident-core.incident.request.delete":        h.handleDelete,
		"tenant.*.incident-core.incident.request.list":          h.handleList,
		"tenant.*.incident-core.incident.request.change_status": h.handleChangeStatus,
		"tenant.*.incident-core.incident.request.assign":        h.handleAssign,
		// Also handle legacy subjects from routes.go
		"tenant.*.incident.incident.request.create":        h.handleCreate,
		"tenant.*.incident.incident.request.get":           h.handleGet,
		"tenant.*.incident.incident.request.update":        h.handleUpdate,
		"tenant.*.incident.incident.request.delete":        h.handleDelete,
		"tenant.*.incident.incident.request.list":          h.handleList,
		"tenant.*.incident.incident.request.change_status": h.handleChangeStatus,
		"tenant.*.incident.incident.request.assign":        h.handleAssign,
	}

	for subject, handler := range handlers {
		queueGroup := "incident-core-" + subject
		wrapped := middleware.Chain(handler,
			middleware.OTel("incident-core"),
			middleware.Tenant(),
			middleware.Auth(),
		)
		_, err := nc.QueueSubscribe(subject, queueGroup, wrapped)
		if err != nil {
			return fmt.Errorf("subscribe %s: %w", subject, err)
		}
	}

	return nil
}

// handleCreate handles incident creation requests.
func (h *Handler) handleCreate(ctx context.Context, msg *nats.Msg) error {
	var req struct {
		Body json.RawMessage `json:"body"`
	}
	if err := json.Unmarshal(msg.Data, &req); err != nil {
		return fmt.Errorf("unmarshal create request: %w", err)
	}

	var incident domain.Incident
	if err := json.Unmarshal(req.Body, &incident); err != nil {
		return fmt.Errorf("unmarshal incident body: %w", err)
	}

	incident.ReporterID = tenant.UserIDFromContext(ctx)

	if err := h.svc.CreateIncident(ctx, &incident); err != nil {
		return err
	}

	return response.Reply(msg, incident)
}

// handleGet handles incident retrieval requests.
func (h *Handler) handleGet(ctx context.Context, msg *nats.Msg) error {
	var req struct {
		PathParams map[string]string `json:"path_params"`
	}
	if err := json.Unmarshal(msg.Data, &req); err != nil {
		return fmt.Errorf("unmarshal get request: %w", err)
	}

	id := req.PathParams["incidentId"]
	incident, err := h.svc.GetIncident(ctx, id)
	if err != nil {
		return err
	}

	return response.Reply(msg, incident)
}

// handleUpdate handles incident update requests.
func (h *Handler) handleUpdate(ctx context.Context, msg *nats.Msg) error {
	var req struct {
		Body       json.RawMessage   `json:"body"`
		PathParams map[string]string `json:"path_params"`
	}
	if err := json.Unmarshal(msg.Data, &req); err != nil {
		return fmt.Errorf("unmarshal update request: %w", err)
	}

	var updates map[string]interface{}
	if err := json.Unmarshal(req.Body, &updates); err != nil {
		return fmt.Errorf("unmarshal update body: %w", err)
	}

	id := req.PathParams["incidentId"]
	incident, err := h.svc.UpdateIncident(ctx, id, updates)
	if err != nil {
		return err
	}

	return response.Reply(msg, incident)
}

// handleDelete handles incident deletion requests.
func (h *Handler) handleDelete(ctx context.Context, msg *nats.Msg) error {
	var req struct {
		PathParams map[string]string `json:"path_params"`
	}
	if err := json.Unmarshal(msg.Data, &req); err != nil {
		return fmt.Errorf("unmarshal delete request: %w", err)
	}

	id := req.PathParams["incidentId"]
	if err := h.svc.DeleteIncident(ctx, id); err != nil {
		return err
	}

	return response.ReplyNoContent(msg)
}

// handleList handles incident listing requests.
func (h *Handler) handleList(ctx context.Context, msg *nats.Msg) error {
	var req struct {
		QueryParams map[string]string `json:"query_params"`
	}
	if err := json.Unmarshal(msg.Data, &req); err != nil {
		return fmt.Errorf("unmarshal list request: %w", err)
	}

	filters := ports.ListFilters{
		Status:   req.QueryParams["status"],
		Priority: req.QueryParams["priority"],
		Assignee: req.QueryParams["assignee"],
		Category: req.QueryParams["category"],
		Search:   req.QueryParams["search"],
		Limit:    20,
	}

	incidents, total, err := h.svc.ListIncidents(ctx, filters)
	if err != nil {
		return err
	}

	return response.Reply(msg, map[string]interface{}{
		"items": incidents,
		"total": total,
	})
}

// handleChangeStatus handles incident status change requests.
func (h *Handler) handleChangeStatus(ctx context.Context, msg *nats.Msg) error {
	var req struct {
		Body       json.RawMessage   `json:"body"`
		PathParams map[string]string `json:"path_params"`
	}
	if err := json.Unmarshal(msg.Data, &req); err != nil {
		return fmt.Errorf("unmarshal status change request: %w", err)
	}

	var body struct {
		Status string `json:"status"`
	}
	if err := json.Unmarshal(req.Body, &body); err != nil {
		return fmt.Errorf("unmarshal status body: %w", err)
	}

	id := req.PathParams["incidentId"]
	incident, err := h.svc.ChangeStatus(ctx, id, domain.IncidentStatus(body.Status))
	if err != nil {
		return err
	}

	return response.Reply(msg, incident)
}

// handleAssign handles incident assignment requests.
func (h *Handler) handleAssign(ctx context.Context, msg *nats.Msg) error {
	var req struct {
		Body       json.RawMessage   `json:"body"`
		PathParams map[string]string `json:"path_params"`
	}
	if err := json.Unmarshal(msg.Data, &req); err != nil {
		return fmt.Errorf("unmarshal assign request: %w", err)
	}

	var body struct {
		AssigneeID string `json:"assignee_id"`
	}
	if err := json.Unmarshal(req.Body, &body); err != nil {
		return fmt.Errorf("unmarshal assign body: %w", err)
	}

	id := req.PathParams["incidentId"]
	incident, err := h.svc.AssignIncident(ctx, id, body.AssigneeID)
	if err != nil {
		return err
	}

	return response.Reply(msg, incident)
}
