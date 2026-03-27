// Package nats provides task NATS request handlers.
// [traces-to: US-INC-04.4.01]
// [traces-to: US-INC-04.4.02]
// [traces-to: US-INC-04.4.03]
// [traces-to: US-INC-04.4.04]
// [traces-to: US-INC-04.4.05]
// [traces-to: US-INC-04.4.06]
// [traces-to: US-INC-04.4.07]
package nats

import (
	"context"
	"encoding/json"

	"github.com/google/uuid"
	"github.com/nats-io/nats.go"

	"github.com/motadata/platform/pkg/sdk/response"
)

func (h *Handler) handleCreateTask(msg *nats.Msg) {
	tenantID, schema, err := extractTenantAndSchema(msg)
	if err != nil {
		respondFail(msg, err)
		return
	}
	ctx := context.Background()
	result, err := h.tasks.Create(ctx, schema, tenantID, msg.Data)
	if err != nil {
		respondFail(msg, err)
		return
	}
	respond(msg, response.OK(json.RawMessage(result)))
}

func (h *Handler) handleListTasks(msg *nats.Msg) {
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
	result, err := h.tasks.ListByIncident(ctx, schema, incidentID, msg.Data)
	if err != nil {
		respondFail(msg, err)
		return
	}
	respond(msg, response.OK(json.RawMessage(result)))
}

func (h *Handler) handleUpdateTask(msg *nats.Msg) {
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
	result, err := h.tasks.Update(ctx, schema, tenantID, id, msg.Data)
	if err != nil {
		respondFail(msg, err)
		return
	}
	respond(msg, response.OK(json.RawMessage(result)))
}

func (h *Handler) handleDeleteTask(msg *nats.Msg) {
	tenantID, schema, err := extractTenantAndSchema(msg)
	if err != nil {
		respondFail(msg, err)
		return
	}
	var req struct {
		ID      string `json:"id"`
		Version int    `json:"version"`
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
	if err := h.tasks.Delete(ctx, schema, tenantID, id, req.Version); err != nil {
		respondFail(msg, err)
		return
	}
	respond(msg, response.OK(nil))
}

func (h *Handler) handleTransitionTask(msg *nats.Msg) {
	tenantID, schema, err := extractTenantAndSchema(msg)
	if err != nil {
		respondFail(msg, err)
		return
	}
	var req struct {
		ID        string `json:"id"`
		NewStatus string `json:"new_status"`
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
	if err := h.tasks.Transition(ctx, schema, tenantID, id, req.NewStatus); err != nil {
		respondFail(msg, err)
		return
	}
	respond(msg, response.OK(nil))
}

// handleTaskCompletion returns the task completion percentage.
// [traces-to: US-INC-04.4.07]
func (h *Handler) handleTaskCompletion(msg *nats.Msg) {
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
	total, completed, pct, err := h.tasks.CompletionPercentage(ctx, schema, incidentID)
	if err != nil {
		respondFail(msg, err)
		return
	}
	data, _ := json.Marshal(map[string]any{
		"total":      total,
		"completed":  completed,
		"percentage": pct,
	})
	respond(msg, response.OK(json.RawMessage(data)))
}
