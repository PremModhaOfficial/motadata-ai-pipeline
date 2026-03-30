// Package nats provides category NATS request handlers.
// [traces-to: US-INC-02.1.01, US-INC-02.1.02, US-INC-02.1.03, US-INC-02.1.04, US-INC-02.1.05, US-INC-02.1.06]
package nats

import (
	"context"

	gonats "github.com/nats-io/nats.go"

	natspkg "github.com/motadata/platform/pkg/nats"
)

// handleCategoryCreate handles category creation requests.
func (h *Handler) handleCategoryCreate(ctx context.Context, msg *gonats.Msg) {
	tenantID := extractTenantID(ctx)
	data, err := decodePayload(msg)
	if err != nil {
		respondErr(msg, err)
		return
	}
	result, err := h.categorySvc.Create(ctx, tenantID, data)
	respondResult(msg, result, err)
}

// handleCategoryGet handles category get-by-ID requests.
func (h *Handler) handleCategoryGet(ctx context.Context, msg *gonats.Msg) {
	tenantID := extractTenantID(ctx)
	data, err := decodePayload(msg)
	if err != nil {
		respondErr(msg, err)
		return
	}
	categoryID, _ := data["id"].(string)
	result, err := h.categorySvc.Get(ctx, tenantID, categoryID)
	respondResult(msg, result, err)
}

// handleCategoryUpdate handles category update requests.
func (h *Handler) handleCategoryUpdate(ctx context.Context, msg *gonats.Msg) {
	tenantID := extractTenantID(ctx)
	data, err := decodePayload(msg)
	if err != nil {
		respondErr(msg, err)
		return
	}
	categoryID, _ := data["id"].(string)
	delete(data, "id")
	result, err := h.categorySvc.Update(ctx, tenantID, categoryID, data)
	respondResult(msg, result, err)
}

// handleCategoryDelete handles category deletion requests.
func (h *Handler) handleCategoryDelete(ctx context.Context, msg *gonats.Msg) {
	tenantID := extractTenantID(ctx)
	data, err := decodePayload(msg)
	if err != nil {
		respondErr(msg, err)
		return
	}
	categoryID, _ := data["id"].(string)
	if err := h.categorySvc.Delete(ctx, tenantID, categoryID); err != nil {
		respondErr(msg, err)
		return
	}
	natspkg.RespondSuccess(msg, map[string]interface{}{"deleted": true})
}

// handleCategoryTree handles category tree requests.
func (h *Handler) handleCategoryTree(ctx context.Context, msg *gonats.Msg) {
	tenantID := extractTenantID(ctx)
	result, err := h.categorySvc.Tree(ctx, tenantID)
	respondResult(msg, result, err)
}

// handleCategoryList handles category list requests.
func (h *Handler) handleCategoryList(ctx context.Context, msg *gonats.Msg) {
	tenantID := extractTenantID(ctx)
	data, err := decodePayload(msg)
	if err != nil {
		respondErr(msg, err)
		return
	}
	page := intFromMap(data, "page", 1)
	pageSize := intFromMap(data, "page_size", 20)
	result, err := h.categorySvc.List(ctx, tenantID, page, pageSize)
	respondResult(msg, result, err)
}
