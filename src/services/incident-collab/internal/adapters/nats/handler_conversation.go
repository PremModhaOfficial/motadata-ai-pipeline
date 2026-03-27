// Package nats provides conversation NATS request handlers.
// [traces-to: US-INC-04.1.01]
// [traces-to: US-INC-04.1.02]
// [traces-to: US-INC-04.1.03]
// [traces-to: US-INC-04.1.05]
// [traces-to: US-INC-04.1.06]
// [traces-to: US-INC-04.1.07]
// [traces-to: US-INC-04.1.08]
package nats

import (
	"context"
	"encoding/json"

	"github.com/google/uuid"
	"github.com/nats-io/nats.go"

	"github.com/motadata/platform/pkg/sdk/response"
)

func (h *Handler) handleCreateConversation(msg *nats.Msg) {
	tenantID, schema, err := extractTenantAndSchema(msg)
	if err != nil {
		respondFail(msg, err)
		return
	}
	ctx := context.Background()
	result, err := h.conversations.Create(ctx, schema, tenantID, msg.Data)
	if err != nil {
		respondFail(msg, err)
		return
	}
	respond(msg, response.OK(json.RawMessage(result)))
}

func (h *Handler) handleListConversations(msg *nats.Msg) {
	_, schema, err := extractTenantAndSchema(msg)
	if err != nil {
		respondFail(msg, err)
		return
	}
	var req struct {
		IncidentID string `json:"incident_id"`
	}
	if err := json.Unmarshal(msg.Data, &req); err != nil {
		respondFail(msg, err)
		return
	}
	incidentID, err := uuid.Parse(req.IncidentID)
	if err != nil {
		respondFail(msg, err)
		return
	}
	ctx := context.Background()
	result, err := h.conversations.ListByIncident(ctx, schema, incidentID, msg.Data)
	if err != nil {
		respondFail(msg, err)
		return
	}
	respond(msg, response.OK(json.RawMessage(result)))
}

func (h *Handler) handleUpdateConversation(msg *nats.Msg) {
	tenantID, schema, err := extractTenantAndSchema(msg)
	if err != nil {
		respondFail(msg, err)
		return
	}
	var req struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal(msg.Data, &req); err != nil {
		respondFail(msg, err)
		return
	}
	id, err := uuid.Parse(req.ID)
	if err != nil {
		respondFail(msg, err)
		return
	}
	ctx := context.Background()
	result, err := h.conversations.Update(ctx, schema, tenantID, id, msg.Data)
	if err != nil {
		respondFail(msg, err)
		return
	}
	respond(msg, response.OK(json.RawMessage(result)))
}

func (h *Handler) handleDeleteConversation(msg *nats.Msg) {
	tenantID, schema, err := extractTenantAndSchema(msg)
	if err != nil {
		respondFail(msg, err)
		return
	}
	var req struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal(msg.Data, &req); err != nil {
		respondFail(msg, err)
		return
	}
	id, err := uuid.Parse(req.ID)
	if err != nil {
		respondFail(msg, err)
		return
	}
	ctx := context.Background()
	if err := h.conversations.Delete(ctx, schema, tenantID, id, msg.Data); err != nil {
		respondFail(msg, err)
		return
	}
	respond(msg, response.OK(nil))
}

// handleCountConversations returns the count of entries for an incident.
// [traces-to: US-INC-04.1.07]
func (h *Handler) handleCountConversations(msg *nats.Msg) {
	_, schema, err := extractTenantAndSchema(msg)
	if err != nil {
		respondFail(msg, err)
		return
	}
	var req struct {
		IncidentID string `json:"incident_id"`
	}
	if err := json.Unmarshal(msg.Data, &req); err != nil {
		respondFail(msg, err)
		return
	}
	incidentID, err := uuid.Parse(req.IncidentID)
	if err != nil {
		respondFail(msg, err)
		return
	}
	ctx := context.Background()
	count, err := h.conversations.CountByIncident(ctx, schema, incidentID)
	if err != nil {
		respondFail(msg, err)
		return
	}
	data, _ := json.Marshal(map[string]int64{"count": count})
	respond(msg, response.OK(json.RawMessage(data)))
}

// handleToggleVisibility toggles the visibility of a conversation entry.
// [traces-to: US-INC-04.1.08]
func (h *Handler) handleToggleVisibility(msg *nats.Msg) {
	tenantID, schema, err := extractTenantAndSchema(msg)
	if err != nil {
		respondFail(msg, err)
		return
	}
	var req struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal(msg.Data, &req); err != nil {
		respondFail(msg, err)
		return
	}
	id, err := uuid.Parse(req.ID)
	if err != nil {
		respondFail(msg, err)
		return
	}
	ctx := context.Background()
	if err := h.conversations.ToggleVisibility(ctx, schema, tenantID, id, msg.Data); err != nil {
		respondFail(msg, err)
		return
	}
	respond(msg, response.OK(nil))
}
