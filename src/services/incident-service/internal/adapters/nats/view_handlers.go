// Package nats provides Batch 7 NATS request handlers for views, filtering, and presets.
// [traces-to: US-INC-01.3.01, US-INC-01.3.02, US-INC-01.3.03, US-INC-01.3.04]
// [traces-to: US-INC-01.3.05, US-INC-01.3.06, US-INC-01.3.07, US-INC-01.3.08]
package nats

import (
	"context"
	"time"

	gonats "github.com/nats-io/nats.go"

	"github.com/motadata/platform/services/incident-service/internal/domain"
)

// handleIncidentListAdvanced handles advanced incident list requests with multi-criteria filtering.
func (h *Handler) handleIncidentListAdvanced(ctx context.Context, msg *gonats.Msg) {
	tenantID := extractTenantID(ctx)
	data, err := decodePayload(msg)
	if err != nil {
		respondErr(msg, err)
		return
	}

	filters := buildListFilters(data)
	result, err := h.viewSvc.ListAdvanced(ctx, tenantID, filters)
	respondResult(msg, result, err)
}

// handleIncidentKanban handles Kanban board view requests (counts by status).
func (h *Handler) handleIncidentKanban(ctx context.Context, msg *gonats.Msg) {
	tenantID := extractTenantID(ctx)
	result, err := h.viewSvc.KanbanByStatus(ctx, tenantID)
	respondResult(msg, result, err)
}

// handleIncidentSearch handles quick search requests.
func (h *Handler) handleIncidentSearch(ctx context.Context, msg *gonats.Msg) {
	tenantID := extractTenantID(ctx)
	data, err := decodePayload(msg)
	if err != nil {
		respondErr(msg, err)
		return
	}

	query, _ := data["query"].(string)
	pageSize := intFromMap(data, "page_size", domain.DefaultListPageSize)
	pageOffset := intFromMap(data, "page_offset", 0)

	result, err := h.viewSvc.Search(ctx, tenantID, query, pageSize, pageOffset)
	respondResult(msg, result, err)
}

// handleIncidentExport handles CSV export requests.
func (h *Handler) handleIncidentExport(ctx context.Context, msg *gonats.Msg) {
	tenantID := extractTenantID(ctx)
	data, err := decodePayload(msg)
	if err != nil {
		respondErr(msg, err)
		return
	}

	filters := buildListFilters(data)
	result, err := h.viewSvc.ExportCSV(ctx, tenantID, filters)
	respondResult(msg, result, err)
}

// handlePresetSave handles filter preset save requests.
func (h *Handler) handlePresetSave(ctx context.Context, msg *gonats.Msg) {
	tenantID := extractTenantID(ctx)
	data, err := decodePayload(msg)
	if err != nil {
		respondErr(msg, err)
		return
	}

	result, err := h.presetSvc.Save(ctx, tenantID, data)
	respondResult(msg, result, err)
}

// handlePresetList handles filter preset list requests.
func (h *Handler) handlePresetList(ctx context.Context, msg *gonats.Msg) {
	tenantID := extractTenantID(ctx)
	result, err := h.presetSvc.List(ctx, tenantID)
	respondResult(msg, result, err)
}

// handlePresetDelete handles filter preset delete requests.
func (h *Handler) handlePresetDelete(ctx context.Context, msg *gonats.Msg) {
	tenantID := extractTenantID(ctx)
	data, err := decodePayload(msg)
	if err != nil {
		respondErr(msg, err)
		return
	}

	presetID, _ := data["id"].(string)
	result, err := h.presetSvc.Delete(ctx, tenantID, presetID)
	respondResult(msg, result, err)
}

// buildListFilters extracts ListFilters from a decoded MsgPack payload.
func buildListFilters(data map[string]interface{}) domain.ListFilters {
	filters := domain.ListFilters{
		PageSize:   intFromMap(data, "page_size", domain.DefaultListPageSize),
		PageOffset: intFromMap(data, "page_offset", 0),
	}

	// Statuses
	if raw, ok := data["statuses"]; ok {
		if arr, ok := raw.([]interface{}); ok {
			for _, v := range arr {
				if s, ok := v.(string); ok {
					filters.Statuses = append(filters.Statuses, s)
				}
			}
		}
	}

	// Priorities
	if raw, ok := data["priorities"]; ok {
		if arr, ok := raw.([]interface{}); ok {
			for _, v := range arr {
				if s, ok := v.(string); ok {
					filters.Priorities = append(filters.Priorities, s)
				}
			}
		}
	}

	if v, ok := data["assignee_id"].(string); ok {
		filters.AssigneeID = v
	}
	if v, ok := data["group_id"].(string); ok {
		filters.GroupID = v
	}
	if v, ok := data["category_id"].(string); ok {
		filters.CategoryID = v
	}
	if v, ok := data["requester_id"].(string); ok {
		filters.RequesterID = v
	}

	// Date range
	if v, ok := data["date_from"].(string); ok && v != "" {
		if t, err := time.Parse(time.RFC3339, v); err == nil {
			filters.DateFrom = &t
		}
	}
	if v, ok := data["date_to"].(string); ok && v != "" {
		if t, err := time.Parse(time.RFC3339, v); err == nil {
			filters.DateTo = &t
		}
	}

	// Custom fields
	if raw, ok := data["custom_fields"]; ok {
		if m, ok := raw.(map[string]interface{}); ok {
			filters.CustomFields = m
		}
	}

	// Sorting
	if v, ok := data["sort_by"].(string); ok {
		filters.SortBy = v
	}
	if v, ok := data["sort_dir"].(string); ok {
		filters.SortDir = v
	}

	// Search query
	if v, ok := data["search_query"].(string); ok {
		filters.SearchQuery = v
	}

	return filters
}
