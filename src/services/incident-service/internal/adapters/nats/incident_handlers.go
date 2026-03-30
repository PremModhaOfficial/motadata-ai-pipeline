// Package nats provides incident NATS request handlers.
// [traces-to: US-INC-01.1.01, US-INC-01.1.02, US-INC-01.1.03, US-INC-01.1.04, US-INC-01.1.05]
package nats

import (
	"context"

	gonats "github.com/nats-io/nats.go"
)

// handleIncidentCreate handles incident creation requests.
func (h *Handler) handleIncidentCreate(ctx context.Context, msg *gonats.Msg) {
	tenantID := extractTenantID(ctx)
	data, err := decodePayload(msg)
	if err != nil {
		respondErr(msg, err)
		return
	}
	result, err := h.incidentSvc.Create(ctx, tenantID, data)
	respondResult(msg, result, err)
}

// handleIncidentGet handles incident get-by-ID requests.
func (h *Handler) handleIncidentGet(ctx context.Context, msg *gonats.Msg) {
	tenantID := extractTenantID(ctx)
	data, err := decodePayload(msg)
	if err != nil {
		respondErr(msg, err)
		return
	}
	incidentID, _ := data["id"].(string)
	result, err := h.incidentSvc.Get(ctx, tenantID, incidentID)
	respondResult(msg, result, err)
}

// handleIncidentUpdate handles incident update requests.
func (h *Handler) handleIncidentUpdate(ctx context.Context, msg *gonats.Msg) {
	tenantID := extractTenantID(ctx)
	data, err := decodePayload(msg)
	if err != nil {
		respondErr(msg, err)
		return
	}
	incidentID, _ := data["id"].(string)
	delete(data, "id")
	result, err := h.incidentSvc.Update(ctx, tenantID, incidentID, data)
	respondResult(msg, result, err)
}

// handleIncidentList handles incident list requests.
func (h *Handler) handleIncidentList(ctx context.Context, msg *gonats.Msg) {
	tenantID := extractTenantID(ctx)
	data, err := decodePayload(msg)
	if err != nil {
		respondErr(msg, err)
		return
	}
	page := intFromMap(data, "page", 1)
	pageSize := intFromMap(data, "page_size", 20)
	filters := make(map[string]interface{})
	for _, key := range []string{"status", "priority", "category_id", "assignee_id"} {
		if v, ok := data[key]; ok {
			filters[key] = v
		}
	}
	result, err := h.incidentSvc.List(ctx, tenantID, filters, page, pageSize)
	respondResult(msg, result, err)
}

// handleIncidentAssign handles incident assignment requests.
func (h *Handler) handleIncidentAssign(ctx context.Context, msg *gonats.Msg) {
	tenantID := extractTenantID(ctx)
	data, err := decodePayload(msg)
	if err != nil {
		respondErr(msg, err)
		return
	}
	incidentID, _ := data["id"].(string)
	assigneeID, _ := data["assignee_id"].(string)
	assigneeType, _ := data["assignee_type"].(string)
	if assigneeType == "" {
		assigneeType = "user"
	}
	result, err := h.incidentSvc.Assign(ctx, tenantID, incidentID, assigneeID, assigneeType)
	respondResult(msg, result, err)
}

// handleIncidentTransition handles incident status transition requests.
func (h *Handler) handleIncidentTransition(ctx context.Context, msg *gonats.Msg) {
	tenantID := extractTenantID(ctx)
	data, err := decodePayload(msg)
	if err != nil {
		respondErr(msg, err)
		return
	}
	incidentID, _ := data["id"].(string)
	newStatus, _ := data["status"].(string)
	result, err := h.incidentSvc.Transition(ctx, tenantID, incidentID, newStatus)
	respondResult(msg, result, err)
}

// intFromMap safely extracts an int from a map, with a default value.
func intFromMap(m map[string]interface{}, key string, defaultVal int) int {
	v, ok := m[key]
	if !ok {
		return defaultVal
	}
	switch val := v.(type) {
	case int:
		return val
	case int64:
		return int(val)
	case float64:
		return int(val)
	case uint64:
		return int(val)
	default:
		return defaultVal
	}
}
