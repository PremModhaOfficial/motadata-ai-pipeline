// Package nats provides escalation rule NATS handlers.
// [traces-to: US-INC-05.3.01, US-INC-05.3.02, US-INC-05.3.03, US-INC-05.3.04]
// [traces-to: US-INC-05.3.05, US-INC-05.3.06, US-INC-05.3.07, US-INC-05.3.08]
// [traces-to: US-INC-05.3.09]
package nats

import (
	"context"

	gonats "github.com/nats-io/nats.go"

	natspkg "github.com/motadata/platform/pkg/nats"
)

func (h *Handler) handleEscCreate(ctx context.Context, msg *gonats.Msg) {
	tenantID := extractTenantID(msg, ctx)
	data, err := decodePayload(msg)
	if err != nil {
		respondErr(msg, err)
		return
	}
	result, err := h.escalationSvc.Create(ctx, tenantID, data)
	if err != nil {
		respondErr(msg, err)
		return
	}
	_ = natspkg.RespondSuccess(msg, result)
}

func (h *Handler) handleEscGet(ctx context.Context, msg *gonats.Msg) {
	tenantID := extractTenantID(msg, ctx)
	data, err := decodePayload(msg)
	if err != nil {
		respondErr(msg, err)
		return
	}
	ruleID, _ := data["id"].(string)
	result, err := h.escalationSvc.Get(ctx, tenantID, ruleID)
	if err != nil {
		respondErr(msg, err)
		return
	}
	_ = natspkg.RespondSuccess(msg, result)
}

func (h *Handler) handleEscUpdate(ctx context.Context, msg *gonats.Msg) {
	tenantID := extractTenantID(msg, ctx)
	data, err := decodePayload(msg)
	if err != nil {
		respondErr(msg, err)
		return
	}
	ruleID, _ := data["id"].(string)
	version := toIntFromPayload(data["version"])
	delete(data, "id")
	delete(data, "version")
	result, err := h.escalationSvc.Update(ctx, tenantID, ruleID, data, version)
	if err != nil {
		respondErr(msg, err)
		return
	}
	_ = natspkg.RespondSuccess(msg, result)
}

func (h *Handler) handleEscDelete(ctx context.Context, msg *gonats.Msg) {
	tenantID := extractTenantID(msg, ctx)
	data, err := decodePayload(msg)
	if err != nil {
		respondErr(msg, err)
		return
	}
	ruleID, _ := data["id"].(string)
	if err := h.escalationSvc.Delete(ctx, tenantID, ruleID); err != nil {
		respondErr(msg, err)
		return
	}
	_ = natspkg.RespondSuccess(msg, map[string]bool{"deleted": true})
}

func (h *Handler) handleEscList(ctx context.Context, msg *gonats.Msg) {
	tenantID := extractTenantID(msg, ctx)
	data, _ := decodePayload(msg)
	policyID, _ := data["policy_id"].(string)
	priority, _ := data["priority"].(string)
	page := toIntFromPayload(data["page"])
	pageSize := toIntFromPayload(data["page_size"])
	if page < 1 {
		page = 1
	}
	if pageSize < 1 {
		pageSize = 20
	}

	var result []byte
	var err error
	if policyID != "" {
		result, err = h.escalationSvc.ListByPolicy(ctx, tenantID, policyID, page, pageSize)
	} else if priority != "" {
		result, err = h.escalationSvc.ListByPriority(ctx, tenantID, priority, page, pageSize)
	} else {
		// Default: list by policy (empty returns all)
		result, err = h.escalationSvc.ListByPolicy(ctx, tenantID, "", page, pageSize)
	}
	if err != nil {
		respondErr(msg, err)
		return
	}
	_ = natspkg.RespondSuccess(msg, result)
}

func (h *Handler) handleEscActivate(ctx context.Context, msg *gonats.Msg) {
	tenantID := extractTenantID(msg, ctx)
	data, err := decodePayload(msg)
	if err != nil {
		respondErr(msg, err)
		return
	}
	ruleID, _ := data["id"].(string)
	version := toIntFromPayload(data["version"])
	result, err := h.escalationSvc.Activate(ctx, tenantID, ruleID, version)
	if err != nil {
		respondErr(msg, err)
		return
	}
	_ = natspkg.RespondSuccess(msg, result)
}

func (h *Handler) handleEscDeactivate(ctx context.Context, msg *gonats.Msg) {
	tenantID := extractTenantID(msg, ctx)
	data, err := decodePayload(msg)
	if err != nil {
		respondErr(msg, err)
		return
	}
	ruleID, _ := data["id"].(string)
	version := toIntFromPayload(data["version"])
	result, err := h.escalationSvc.Deactivate(ctx, tenantID, ruleID, version)
	if err != nil {
		respondErr(msg, err)
		return
	}
	_ = natspkg.RespondSuccess(msg, result)
}

func (h *Handler) handleEscReorder(ctx context.Context, msg *gonats.Msg) {
	tenantID := extractTenantID(msg, ctx)
	data, err := decodePayload(msg)
	if err != nil {
		respondErr(msg, err)
		return
	}
	ordersRaw, _ := data["orders"].(map[string]interface{})
	orders := make(map[string]int, len(ordersRaw))
	for k, v := range ordersRaw {
		orders[k] = toIntFromPayload(v)
	}
	if err := h.escalationSvc.Reorder(ctx, tenantID, orders); err != nil {
		respondErr(msg, err)
		return
	}
	_ = natspkg.RespondSuccess(msg, map[string]bool{"reordered": true})
}

func (h *Handler) handleTimerStatus(ctx context.Context, msg *gonats.Msg) {
	tenantID := extractTenantID(msg, ctx)
	data, err := decodePayload(msg)
	if err != nil {
		respondErr(msg, err)
		return
	}
	incidentID, _ := data["incident_id"].(string)
	result, err := h.timerSvc.GetStatus(ctx, tenantID, incidentID)
	if err != nil {
		respondErr(msg, err)
		return
	}
	_ = natspkg.RespondSuccess(msg, result)
}
