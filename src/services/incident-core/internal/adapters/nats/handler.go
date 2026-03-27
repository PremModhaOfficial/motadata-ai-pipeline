// Package nats implements NATS request handlers for incident-core-service.
// [traces-to: US-INC-01.1.01]
// [traces-to: US-INC-01.1.02]
// [traces-to: US-INC-01.1.03]
// [traces-to: US-INC-01.1.04]
// [traces-to: US-INC-01.1.05]
// [traces-to: US-INC-01.1.06]
// [traces-to: US-INC-01.2.01]
// [traces-to: US-INC-01.2.02]
// [traces-to: US-INC-01.2.03]
// [traces-to: US-INC-01.2.05]
// [traces-to: US-INC-01.3.01]
// [traces-to: US-INC-01.3.08]
// [traces-to: US-INC-01.4.01]
// [traces-to: US-INC-01.5.01]
// [traces-to: US-INC-01.5.02]
// [traces-to: US-INC-01.5.03]
package nats

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"strings"

	"github.com/google/uuid"
	"github.com/nats-io/nats.go"

	sdknats "github.com/motadata/platform/pkg/sdk/nats"
	"github.com/motadata/platform/pkg/sdk/response"
	"github.com/motadata/platform/services/incident-core/internal/application"
)

// Handler holds all NATS RPC handlers for incident-core-service.
type Handler struct {
	client    *sdknats.NATSClient
	incidents *application.IncidentAppService
	audits    *application.AuditAppService
	links     *application.LinkAppService
	presets   *application.FilterPresetAppService
}

// NewHandler creates a new NATS Handler with all application services.
func NewHandler(
	client *sdknats.NATSClient,
	incidents *application.IncidentAppService,
	audits *application.AuditAppService,
	links *application.LinkAppService,
	presets *application.FilterPresetAppService,
) *Handler {
	return &Handler{
		client:    client,
		incidents: incidents,
		audits:    audits,
		links:     links,
		presets:   presets,
	}
}

// RegisterAll registers all NATS queue subscriptions for RPC handlers.
func (h *Handler) RegisterAll() error {
	subs := []struct {
		subject string
		queue   string
		handler nats.MsgHandler
	}{
		{"tenant.*.incident-core.incident.request.create", "incident-core-incident-create", h.handleCreateIncident},
		{"tenant.*.incident-core.incident.request.get", "incident-core-incident-get", h.handleGetIncident},
		{"tenant.*.incident-core.incident.request.update", "incident-core-incident-update", h.handleUpdateIncident},
		{"tenant.*.incident-core.incident.request.list", "incident-core-incident-list", h.handleListIncidents},
		{"tenant.*.incident-core.incident.request.delete", "incident-core-incident-delete", h.handleDeleteIncident},
		{"tenant.*.incident-core.incident.request.transition", "incident-core-incident-transition", h.handleTransitionStatus},
		{"tenant.*.incident-core.incident.request.assign", "incident-core-incident-assign", h.handleAssignIncident},
		{"tenant.*.incident-core.incident.request.unassign", "incident-core-incident-unassign", h.handleUnassignIncident},
		{"tenant.*.incident-core.audit.request.list", "incident-core-audit-list", h.handleListAudits},
		{"tenant.*.incident-core.link.request.create", "incident-core-link-create", h.handleCreateLink},
		{"tenant.*.incident-core.link.request.delete", "incident-core-link-delete", h.handleDeleteLink},
		{"tenant.*.incident-core.link.request.list", "incident-core-link-list", h.handleListLinks},
		{"tenant.*.incident-core.preset.request.create", "incident-core-preset-create", h.handleCreatePreset},
		{"tenant.*.incident-core.preset.request.list", "incident-core-preset-list", h.handleListPresets},
		{"tenant.*.incident-core.preset.request.delete", "incident-core-preset-delete", h.handleDeletePreset},
	}

	for _, s := range subs {
		if _, err := h.client.QueueSubscribeRequest(s.subject, s.queue, s.handler); err != nil {
			return err
		}
	}
	return nil
}

// extractTenantID parses the tenant ID from a NATS subject.
func extractTenantID(subject string) string {
	parts := strings.Split(subject, ".")
	if len(parts) >= 2 {
		return parts[1]
	}
	return ""
}

// schemaFromTenantID derives the tenant schema name from a tenant ID.
func schemaFromTenantID(tenantID string) string {
	if tenantID == "" {
		return "_mgmt"
	}
	clean := strings.ReplaceAll(tenantID, "-", "")
	if len(clean) >= 8 {
		return "t_" + clean[:8]
	}
	return "t_" + clean
}

// respondError sends a standard error response via NATS.
func respondError(msg *nats.Msg, err error) {
	if respErr := msg.Respond(response.FailFromError(err)); respErr != nil {
		slog.Error("failed to respond with error", "error", respErr)
	}
}

// respondOK sends a success response with data via NATS.
func respondOK(msg *nats.Msg, data any) {
	if err := msg.Respond(response.OK(data)); err != nil {
		slog.Error("failed to respond with success", "error", err)
	}
}

// respondOKRaw sends a success response wrapping pre-serialized JSON bytes.
func respondOKRaw(msg *nats.Msg, raw json.RawMessage) {
	if err := msg.Respond(response.OK(raw)); err != nil {
		slog.Error("failed to respond with success", "error", err)
	}
}

// handleCreateIncident processes an incident creation request.
// [traces-to: US-INC-01.1.01]
func (h *Handler) handleCreateIncident(msg *nats.Msg) {
	ctx := context.Background()
	tenantID := extractTenantID(msg.Subject)
	if tenantID == "" {
		respondError(msg, fmt.Errorf("tenant ID missing from subject"))
		return
	}
	schemaName := schemaFromTenantID(tenantID)

	result, err := h.incidents.CreateIncident(ctx, schemaName, tenantID, msg.Data)
	if err != nil {
		slog.Error("create incident failed", "error", err, "tenant_id", tenantID)
		respondError(msg, err)
		return
	}
	respondOKRaw(msg, result)
}

// handleGetIncident processes a get-incident-by-ID request.
// [traces-to: US-INC-01.1.02]
func (h *Handler) handleGetIncident(msg *nats.Msg) {
	ctx := context.Background()
	tenantID := extractTenantID(msg.Subject)
	if tenantID == "" {
		respondError(msg, fmt.Errorf("tenant ID missing from subject"))
		return
	}
	schemaName := schemaFromTenantID(tenantID)

	var req struct {
		ID uuid.UUID `json:"id"`
	}
	if err := json.Unmarshal(msg.Data, &req); err != nil {
		respondError(msg, fmt.Errorf("unmarshal get request: %w", err))
		return
	}

	inc, err := h.incidents.GetIncident(ctx, schemaName, req.ID)
	if err != nil {
		slog.Error("get incident failed", "error", err, "id", req.ID)
		respondError(msg, err)
		return
	}
	respondOK(msg, inc)
}

// handleUpdateIncident processes an incident update request.
// [traces-to: US-INC-01.1.03]
func (h *Handler) handleUpdateIncident(msg *nats.Msg) {
	ctx := context.Background()
	tenantID := extractTenantID(msg.Subject)
	if tenantID == "" {
		respondError(msg, fmt.Errorf("tenant ID missing from subject"))
		return
	}
	schemaName := schemaFromTenantID(tenantID)

	var envelope struct {
		ID uuid.UUID `json:"id"`
	}
	if err := json.Unmarshal(msg.Data, &envelope); err != nil {
		respondError(msg, fmt.Errorf("unmarshal update envelope: %w", err))
		return
	}

	result, err := h.incidents.UpdateIncident(ctx, schemaName, tenantID, envelope.ID, msg.Data)
	if err != nil {
		slog.Error("update incident failed", "error", err, "id", envelope.ID)
		respondError(msg, err)
		return
	}
	respondOKRaw(msg, result)
}

// handleListIncidents processes an incident list request.
// [traces-to: US-INC-01.3.01]
func (h *Handler) handleListIncidents(msg *nats.Msg) {
	ctx := context.Background()
	tenantID := extractTenantID(msg.Subject)
	if tenantID == "" {
		respondError(msg, fmt.Errorf("tenant ID missing from subject"))
		return
	}
	schemaName := schemaFromTenantID(tenantID)

	result, err := h.incidents.ListIncidents(ctx, schemaName, msg.Data)
	if err != nil {
		slog.Error("list incidents failed", "error", err)
		respondError(msg, err)
		return
	}
	respondOKRaw(msg, result)
}

// handleDeleteIncident processes an incident deletion request.
func (h *Handler) handleDeleteIncident(msg *nats.Msg) {
	ctx := context.Background()
	tenantID := extractTenantID(msg.Subject)
	if tenantID == "" {
		respondError(msg, fmt.Errorf("tenant ID missing from subject"))
		return
	}
	schemaName := schemaFromTenantID(tenantID)

	var req struct {
		ID      uuid.UUID `json:"id"`
		Version int       `json:"version"`
	}
	if err := json.Unmarshal(msg.Data, &req); err != nil {
		respondError(msg, fmt.Errorf("unmarshal delete request: %w", err))
		return
	}

	if err := h.incidents.DeleteIncident(ctx, schemaName, tenantID, req.ID, req.Version); err != nil {
		slog.Error("delete incident failed", "error", err, "id", req.ID)
		respondError(msg, err)
		return
	}
	respondOK(msg, map[string]bool{"deleted": true})
}

// handleTransitionStatus processes a status transition request.
// [traces-to: US-INC-01.1.04]
// [traces-to: US-INC-01.1.05]
// [traces-to: US-INC-01.1.06]
func (h *Handler) handleTransitionStatus(msg *nats.Msg) {
	ctx := context.Background()
	tenantID := extractTenantID(msg.Subject)
	if tenantID == "" {
		respondError(msg, fmt.Errorf("tenant ID missing from subject"))
		return
	}
	schemaName := schemaFromTenantID(tenantID)

	var req struct {
		ID        uuid.UUID `json:"id"`
		NewStatus string    `json:"new_status"`
		UserID    uuid.UUID `json:"user_id"`
	}
	if err := json.Unmarshal(msg.Data, &req); err != nil {
		respondError(msg, fmt.Errorf("unmarshal transition request: %w", err))
		return
	}

	if err := h.incidents.TransitionStatus(ctx, schemaName, tenantID, req.ID, req.NewStatus, req.UserID); err != nil {
		slog.Error("transition status failed", "error", err, "id", req.ID)
		respondError(msg, err)
		return
	}
	respondOK(msg, map[string]string{"status": req.NewStatus})
}

// handleAssignIncident processes an assignment request.
// [traces-to: US-INC-01.2.01]
// [traces-to: US-INC-01.2.02]
// [traces-to: US-INC-01.2.03]
func (h *Handler) handleAssignIncident(msg *nats.Msg) {
	ctx := context.Background()
	tenantID := extractTenantID(msg.Subject)
	if tenantID == "" {
		respondError(msg, fmt.Errorf("tenant ID missing from subject"))
		return
	}
	schemaName := schemaFromTenantID(tenantID)

	var req struct {
		ID         uuid.UUID  `json:"id"`
		AssigneeID *uuid.UUID `json:"assignee_id,omitempty"`
		GroupID    *uuid.UUID `json:"group_id,omitempty"`
		UserID     uuid.UUID  `json:"user_id"`
	}
	if err := json.Unmarshal(msg.Data, &req); err != nil {
		respondError(msg, fmt.Errorf("unmarshal assign request: %w", err))
		return
	}

	if err := h.incidents.AssignIncident(ctx, schemaName, tenantID, req.ID, req.AssigneeID, req.GroupID, req.UserID); err != nil {
		slog.Error("assign incident failed", "error", err, "id", req.ID)
		respondError(msg, err)
		return
	}
	respondOK(msg, map[string]bool{"assigned": true})
}

// handleUnassignIncident processes an unassignment request.
// [traces-to: US-INC-01.2.05]
func (h *Handler) handleUnassignIncident(msg *nats.Msg) {
	ctx := context.Background()
	tenantID := extractTenantID(msg.Subject)
	if tenantID == "" {
		respondError(msg, fmt.Errorf("tenant ID missing from subject"))
		return
	}
	schemaName := schemaFromTenantID(tenantID)

	var req struct {
		ID     uuid.UUID `json:"id"`
		UserID uuid.UUID `json:"user_id"`
	}
	if err := json.Unmarshal(msg.Data, &req); err != nil {
		respondError(msg, fmt.Errorf("unmarshal unassign request: %w", err))
		return
	}

	if err := h.incidents.UnassignIncident(ctx, schemaName, tenantID, req.ID, req.UserID); err != nil {
		slog.Error("unassign incident failed", "error", err, "id", req.ID)
		respondError(msg, err)
		return
	}
	respondOK(msg, map[string]bool{"unassigned": true})
}

// handleListAudits processes a list-audit-entries request.
// [traces-to: US-INC-01.4.01]
func (h *Handler) handleListAudits(msg *nats.Msg) {
	ctx := context.Background()
	tenantID := extractTenantID(msg.Subject)
	if tenantID == "" {
		respondError(msg, fmt.Errorf("tenant ID missing from subject"))
		return
	}
	schemaName := schemaFromTenantID(tenantID)

	var req struct {
		IncidentID uuid.UUID `json:"incident_id"`
	}
	if err := json.Unmarshal(msg.Data, &req); err != nil {
		respondError(msg, fmt.Errorf("unmarshal audit list request: %w", err))
		return
	}

	result, err := h.audits.ListByIncident(ctx, schemaName, req.IncidentID, msg.Data)
	if err != nil {
		slog.Error("list audits failed", "error", err)
		respondError(msg, err)
		return
	}
	respondOKRaw(msg, result)
}

// handleCreateLink processes a link creation request.
// [traces-to: US-INC-01.5.01]
func (h *Handler) handleCreateLink(msg *nats.Msg) {
	ctx := context.Background()
	tenantID := extractTenantID(msg.Subject)
	if tenantID == "" {
		respondError(msg, fmt.Errorf("tenant ID missing from subject"))
		return
	}
	schemaName := schemaFromTenantID(tenantID)

	result, err := h.links.CreateLink(ctx, schemaName, tenantID, msg.Data)
	if err != nil {
		slog.Error("create link failed", "error", err)
		respondError(msg, err)
		return
	}
	respondOKRaw(msg, result)
}

// handleDeleteLink processes a link deletion request.
// [traces-to: US-INC-01.5.03]
func (h *Handler) handleDeleteLink(msg *nats.Msg) {
	ctx := context.Background()
	tenantID := extractTenantID(msg.Subject)
	if tenantID == "" {
		respondError(msg, fmt.Errorf("tenant ID missing from subject"))
		return
	}
	schemaName := schemaFromTenantID(tenantID)

	var req struct {
		ID      uuid.UUID `json:"id"`
		Version int       `json:"version"`
	}
	if err := json.Unmarshal(msg.Data, &req); err != nil {
		respondError(msg, fmt.Errorf("unmarshal delete link request: %w", err))
		return
	}

	if err := h.links.DeleteLink(ctx, schemaName, req.ID, req.Version); err != nil {
		slog.Error("delete link failed", "error", err, "id", req.ID)
		respondError(msg, err)
		return
	}
	respondOK(msg, map[string]bool{"deleted": true})
}

// handleListLinks processes a list-links request.
// [traces-to: US-INC-01.5.02]
func (h *Handler) handleListLinks(msg *nats.Msg) {
	ctx := context.Background()
	tenantID := extractTenantID(msg.Subject)
	if tenantID == "" {
		respondError(msg, fmt.Errorf("tenant ID missing from subject"))
		return
	}
	schemaName := schemaFromTenantID(tenantID)

	var req struct {
		IncidentID uuid.UUID `json:"incident_id"`
	}
	if err := json.Unmarshal(msg.Data, &req); err != nil {
		respondError(msg, fmt.Errorf("unmarshal list links request: %w", err))
		return
	}

	result, err := h.links.ListByIncident(ctx, schemaName, req.IncidentID, msg.Data)
	if err != nil {
		slog.Error("list links failed", "error", err)
		respondError(msg, err)
		return
	}
	respondOKRaw(msg, result)
}

// handleCreatePreset processes a preset creation request.
// [traces-to: US-INC-01.3.08]
func (h *Handler) handleCreatePreset(msg *nats.Msg) {
	ctx := context.Background()
	tenantID := extractTenantID(msg.Subject)
	if tenantID == "" {
		respondError(msg, fmt.Errorf("tenant ID missing from subject"))
		return
	}
	schemaName := schemaFromTenantID(tenantID)

	result, err := h.presets.CreatePreset(ctx, schemaName, msg.Data)
	if err != nil {
		slog.Error("create preset failed", "error", err)
		respondError(msg, err)
		return
	}
	respondOKRaw(msg, result)
}

// handleListPresets processes a list-presets request.
// [traces-to: US-INC-01.3.08]
func (h *Handler) handleListPresets(msg *nats.Msg) {
	ctx := context.Background()
	tenantID := extractTenantID(msg.Subject)
	if tenantID == "" {
		respondError(msg, fmt.Errorf("tenant ID missing from subject"))
		return
	}
	schemaName := schemaFromTenantID(tenantID)

	var req struct {
		OwnerID uuid.UUID `json:"owner_id"`
	}
	if err := json.Unmarshal(msg.Data, &req); err != nil {
		respondError(msg, fmt.Errorf("unmarshal list presets request: %w", err))
		return
	}

	result, err := h.presets.ListByOwner(ctx, schemaName, req.OwnerID, msg.Data)
	if err != nil {
		slog.Error("list presets failed", "error", err)
		respondError(msg, err)
		return
	}
	respondOKRaw(msg, result)
}

// handleDeletePreset processes a preset deletion request.
// [traces-to: US-INC-01.3.08]
func (h *Handler) handleDeletePreset(msg *nats.Msg) {
	ctx := context.Background()
	tenantID := extractTenantID(msg.Subject)
	if tenantID == "" {
		respondError(msg, fmt.Errorf("tenant ID missing from subject"))
		return
	}
	schemaName := schemaFromTenantID(tenantID)

	var req struct {
		ID      uuid.UUID `json:"id"`
		Version int       `json:"version"`
	}
	if err := json.Unmarshal(msg.Data, &req); err != nil {
		respondError(msg, fmt.Errorf("unmarshal delete preset request: %w", err))
		return
	}

	if err := h.presets.DeletePreset(ctx, schemaName, req.ID, req.Version); err != nil {
		slog.Error("delete preset failed", "error", err, "id", req.ID)
		respondError(msg, err)
		return
	}
	respondOK(msg, map[string]bool{"deleted": true})
}
