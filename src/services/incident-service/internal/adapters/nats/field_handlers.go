// Package nats provides custom field NATS request handlers.
// [traces-to: US-INC-02.2.01, US-INC-02.2.02, US-INC-02.2.03, US-INC-02.2.04, US-INC-02.2.05]
package nats

import (
	"context"

	gonats "github.com/nats-io/nats.go"

	natspkg "github.com/motadata/platform/pkg/nats"
)

// handleFieldCreate handles custom field creation requests.
func (h *Handler) handleFieldCreate(ctx context.Context, msg *gonats.Msg) {
	tenantID := extractTenantID(ctx)
	data, err := decodePayload(msg)
	if err != nil {
		respondErr(msg, err)
		return
	}
	result, err := h.fieldSvc.Create(ctx, tenantID, data)
	respondResult(msg, result, err)
}

// handleFieldGet handles custom field get-by-ID requests.
func (h *Handler) handleFieldGet(ctx context.Context, msg *gonats.Msg) {
	tenantID := extractTenantID(ctx)
	data, err := decodePayload(msg)
	if err != nil {
		respondErr(msg, err)
		return
	}
	fieldID, _ := data["id"].(string)
	result, err := h.fieldSvc.Get(ctx, tenantID, fieldID)
	respondResult(msg, result, err)
}

// handleFieldUpdate handles custom field update requests.
func (h *Handler) handleFieldUpdate(ctx context.Context, msg *gonats.Msg) {
	tenantID := extractTenantID(ctx)
	data, err := decodePayload(msg)
	if err != nil {
		respondErr(msg, err)
		return
	}
	fieldID, _ := data["id"].(string)
	delete(data, "id")
	result, err := h.fieldSvc.Update(ctx, tenantID, fieldID, data)
	respondResult(msg, result, err)
}

// handleFieldDelete handles custom field delete requests.
func (h *Handler) handleFieldDelete(ctx context.Context, msg *gonats.Msg) {
	tenantID := extractTenantID(ctx)
	data, err := decodePayload(msg)
	if err != nil {
		respondErr(msg, err)
		return
	}
	fieldID, _ := data["id"].(string)
	if err := h.fieldSvc.Delete(ctx, tenantID, fieldID); err != nil {
		respondErr(msg, err)
		return
	}
	natspkg.RespondSuccess(msg, map[string]interface{}{"deleted": true})
}

// handleFieldList handles custom field list requests.
func (h *Handler) handleFieldList(ctx context.Context, msg *gonats.Msg) {
	tenantID := extractTenantID(ctx)
	data, err := decodePayload(msg)
	if err != nil {
		respondErr(msg, err)
		return
	}
	page := intFromMap(data, "page", 1)
	pageSize := intFromMap(data, "page_size", 20)
	result, err := h.fieldSvc.List(ctx, tenantID, page, pageSize)
	respondResult(msg, result, err)
}
