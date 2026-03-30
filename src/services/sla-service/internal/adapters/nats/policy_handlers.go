// Package nats provides SLA policy NATS handlers.
// [traces-to: US-INC-05.1.01, US-INC-05.1.02, US-INC-05.1.03, US-INC-05.1.04]
// [traces-to: US-INC-05.1.05, US-INC-05.1.06]
package nats

import (
	"context"

	gonats "github.com/nats-io/nats.go"

	natspkg "github.com/motadata/platform/pkg/nats"
)

func (h *Handler) handlePolicyCreate(ctx context.Context, msg *gonats.Msg) {
	tenantID := extractTenantID(msg, ctx)
	data, err := decodePayload(msg)
	if err != nil {
		respondErr(msg, err)
		return
	}
	result, err := h.policySvc.CreatePolicy(ctx, tenantID, data)
	if err != nil {
		respondErr(msg, err)
		return
	}
	_ = natspkg.RespondSuccess(msg, result)
}

func (h *Handler) handlePolicyGet(ctx context.Context, msg *gonats.Msg) {
	tenantID := extractTenantID(msg, ctx)
	data, err := decodePayload(msg)
	if err != nil {
		respondErr(msg, err)
		return
	}
	policyID, _ := data["id"].(string)
	result, err := h.policySvc.GetPolicy(ctx, tenantID, policyID)
	if err != nil {
		respondErr(msg, err)
		return
	}
	_ = natspkg.RespondSuccess(msg, result)
}

func (h *Handler) handlePolicyUpdate(ctx context.Context, msg *gonats.Msg) {
	tenantID := extractTenantID(msg, ctx)
	data, err := decodePayload(msg)
	if err != nil {
		respondErr(msg, err)
		return
	}
	policyID, _ := data["id"].(string)
	version := toIntFromPayload(data["version"])
	delete(data, "id")
	delete(data, "version")
	result, err := h.policySvc.UpdatePolicy(ctx, tenantID, policyID, data, version)
	if err != nil {
		respondErr(msg, err)
		return
	}
	_ = natspkg.RespondSuccess(msg, result)
}

func (h *Handler) handlePolicyDelete(ctx context.Context, msg *gonats.Msg) {
	tenantID := extractTenantID(msg, ctx)
	data, err := decodePayload(msg)
	if err != nil {
		respondErr(msg, err)
		return
	}
	policyID, _ := data["id"].(string)
	if err := h.policySvc.DeletePolicy(ctx, tenantID, policyID); err != nil {
		respondErr(msg, err)
		return
	}
	_ = natspkg.RespondSuccess(msg, map[string]bool{"deleted": true})
}

func (h *Handler) handlePolicyList(ctx context.Context, msg *gonats.Msg) {
	tenantID := extractTenantID(msg, ctx)
	data, _ := decodePayload(msg)
	page := toIntFromPayload(data["page"])
	pageSize := toIntFromPayload(data["page_size"])
	if page < 1 {
		page = 1
	}
	if pageSize < 1 {
		pageSize = 20
	}
	result, err := h.policySvc.ListPolicies(ctx, tenantID, page, pageSize)
	if err != nil {
		respondErr(msg, err)
		return
	}
	_ = natspkg.RespondSuccess(msg, result)
}

func (h *Handler) handlePolicyGetDefault(ctx context.Context, msg *gonats.Msg) {
	tenantID := extractTenantID(msg, ctx)
	result, err := h.policySvc.GetDefault(ctx, tenantID)
	if err != nil {
		respondErr(msg, err)
		return
	}
	_ = natspkg.RespondSuccess(msg, result)
}

func (h *Handler) handleTargetSet(ctx context.Context, msg *gonats.Msg) {
	tenantID := extractTenantID(msg, ctx)
	data, err := decodePayload(msg)
	if err != nil {
		respondErr(msg, err)
		return
	}
	result, err := h.policySvc.SetTarget(ctx, tenantID, data)
	if err != nil {
		respondErr(msg, err)
		return
	}
	_ = natspkg.RespondSuccess(msg, result)
}

func (h *Handler) handleTargetList(ctx context.Context, msg *gonats.Msg) {
	tenantID := extractTenantID(msg, ctx)
	data, err := decodePayload(msg)
	if err != nil {
		respondErr(msg, err)
		return
	}
	policyID, _ := data["policy_id"].(string)
	result, err := h.policySvc.GetTargetsSummary(ctx, tenantID, policyID)
	if err != nil {
		respondErr(msg, err)
		return
	}
	_ = natspkg.RespondSuccess(msg, result)
}
