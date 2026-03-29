// Package nats provides entity link NATS request handlers.
// [traces-to: US-INC-01.5.01, US-INC-01.5.02, US-INC-01.5.03, US-INC-01.5.04]
// [traces-to: US-INC-01.5.05, US-INC-01.5.06]
package nats

import (
	"context"

	gonats "github.com/nats-io/nats.go"

	natspkg "github.com/motadata/platform/pkg/nats"
)

// handleLinkAdd handles entity link creation requests.
func (h *Handler) handleLinkAdd(ctx context.Context, msg *gonats.Msg) {
	tenantID := extractTenantID(ctx)
	data, err := decodePayload(msg)
	if err != nil {
		respondErr(msg, err)
		return
	}
	result, err := h.linkSvc.AddLink(ctx, tenantID, data)
	respondResult(msg, result, err)
}

// handleLinkRemove handles entity link removal requests.
func (h *Handler) handleLinkRemove(ctx context.Context, msg *gonats.Msg) {
	tenantID := extractTenantID(ctx)
	data, err := decodePayload(msg)
	if err != nil {
		respondErr(msg, err)
		return
	}
	linkID, _ := data["id"].(string)
	if removeErr := h.linkSvc.RemoveLink(ctx, tenantID, linkID); removeErr != nil {
		respondErr(msg, removeErr)
		return
	}
	natspkg.RespondSuccess(msg, map[string]interface{}{"removed": true})
}

// handleLinkList handles entity link list requests.
func (h *Handler) handleLinkList(ctx context.Context, msg *gonats.Msg) {
	tenantID := extractTenantID(ctx)
	data, err := decodePayload(msg)
	if err != nil {
		respondErr(msg, err)
		return
	}
	incidentID, _ := data["incident_id"].(string)
	result, err := h.linkSvc.ListLinks(ctx, tenantID, incidentID)
	respondResult(msg, result, err)
}
