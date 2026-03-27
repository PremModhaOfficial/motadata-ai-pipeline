// Package nats provides worklog NATS request handlers.
// [traces-to: US-INC-04.2.01]
// [traces-to: US-INC-04.2.02]
// [traces-to: US-INC-04.2.03]
// [traces-to: US-INC-04.2.04]
// [traces-to: US-INC-04.2.05]
// [traces-to: US-INC-04.2.06]
package nats

import (
	"context"
	"encoding/json"
	"time"

	"github.com/google/uuid"
	"github.com/nats-io/nats.go"

	"github.com/motadata/platform/pkg/sdk/response"
)

func (h *Handler) handleCreateWorklog(msg *nats.Msg) {
	tenantID, schema, err := extractTenantAndSchema(msg)
	if err != nil {
		respondFail(msg, err)
		return
	}
	ctx := context.Background()
	result, err := h.worklogs.Create(ctx, schema, tenantID, msg.Data)
	if err != nil {
		respondFail(msg, err)
		return
	}
	respond(msg, response.OK(json.RawMessage(result)))
}

func (h *Handler) handleListWorklogs(msg *nats.Msg) {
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
	result, err := h.worklogs.ListByIncident(ctx, schema, incidentID, msg.Data)
	if err != nil {
		respondFail(msg, err)
		return
	}
	respond(msg, response.OK(json.RawMessage(result)))
}

func (h *Handler) handleUpdateWorklog(msg *nats.Msg) {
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
	result, err := h.worklogs.Update(ctx, schema, tenantID, id, msg.Data)
	if err != nil {
		respondFail(msg, err)
		return
	}
	respond(msg, response.OK(json.RawMessage(result)))
}

func (h *Handler) handleDeleteWorklog(msg *nats.Msg) {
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
	if err := h.worklogs.Delete(ctx, schema, tenantID, id, req.Version); err != nil {
		respondFail(msg, err)
		return
	}
	respond(msg, response.OK(nil))
}

// handleTotalTimeSpent returns the total time spent for an incident.
// [traces-to: US-INC-04.2.05]
func (h *Handler) handleTotalTimeSpent(msg *nats.Msg) {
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
	total, err := h.worklogs.TotalTimeSpent(ctx, schema, incidentID)
	if err != nil {
		respondFail(msg, err)
		return
	}
	data, _ := json.Marshal(map[string]int64{"total_seconds": total})
	respond(msg, response.OK(json.RawMessage(data)))
}

// handleTimeRollup returns total time for a date range.
// [traces-to: US-INC-04.2.06]
func (h *Handler) handleTimeRollup(msg *nats.Msg) {
	_, schema, err := extractTenantAndSchema(msg)
	if err != nil {
		respondFail(msg, err)
		return
	}
	var req struct {
		IncidentID string `json:"incident_id"`
		From       string `json:"from"`
		To         string `json:"to"`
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
	from, err := time.Parse("2006-01-02", req.From)
	if err != nil {
		respondFail(msg, err)
		return
	}
	to, err := time.Parse("2006-01-02", req.To)
	if err != nil {
		respondFail(msg, err)
		return
	}
	ctx := context.Background()
	total, err := h.worklogs.TimeRollupByDateRange(ctx, schema, incidentID, from, to)
	if err != nil {
		respondFail(msg, err)
		return
	}
	data, _ := json.Marshal(map[string]int64{"total_seconds": total})
	respond(msg, response.OK(json.RawMessage(data)))
}
