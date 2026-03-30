// Package nats provides collaboration NATS request handlers.
// [traces-to: US-INC-04.1.01, US-INC-04.1.02, US-INC-04.1.03, US-INC-04.1.04]
// [traces-to: US-INC-04.1.05, US-INC-04.1.06, US-INC-04.1.07, US-INC-04.1.08]
// [traces-to: US-INC-04.2.01, US-INC-04.2.02, US-INC-04.2.03, US-INC-04.2.04]
// [traces-to: US-INC-04.2.05, US-INC-04.2.06]
// [traces-to: US-INC-04.3.01, US-INC-04.3.02, US-INC-04.3.03, US-INC-04.3.04]
// [traces-to: US-INC-04.3.05, US-INC-04.3.06]
package nats

import (
	"context"

	gonats "github.com/nats-io/nats.go"

	natspkg "github.com/motadata/platform/pkg/nats"
)

// handleConversationAdd handles adding a conversation entry.
func (h *Handler) handleConversationAdd(ctx context.Context, msg *gonats.Msg) {
	tenantID := extractTenantID(ctx)
	data, err := decodePayload(msg)
	if err != nil {
		respondErr(msg, err)
		return
	}
	result, err := h.collabSvc.AddConversation(ctx, tenantID, data)
	respondResult(msg, result, err)
}

// handleConversationEdit handles editing a conversation entry.
func (h *Handler) handleConversationEdit(ctx context.Context, msg *gonats.Msg) {
	tenantID := extractTenantID(ctx)
	data, err := decodePayload(msg)
	if err != nil {
		respondErr(msg, err)
		return
	}
	entryID, _ := data["id"].(string)
	delete(data, "id")
	result, err := h.collabSvc.EditConversation(ctx, tenantID, entryID, data)
	respondResult(msg, result, err)
}

// handleConversationDelete handles deleting a conversation entry.
func (h *Handler) handleConversationDelete(ctx context.Context, msg *gonats.Msg) {
	tenantID := extractTenantID(ctx)
	data, err := decodePayload(msg)
	if err != nil {
		respondErr(msg, err)
		return
	}
	entryID, _ := data["id"].(string)
	if deleteErr := h.collabSvc.DeleteConversation(ctx, tenantID, entryID); deleteErr != nil {
		respondErr(msg, deleteErr)
		return
	}
	natspkg.RespondSuccess(msg, map[string]interface{}{"deleted": true})
}

// handleConversationList handles listing conversations for an incident.
func (h *Handler) handleConversationList(ctx context.Context, msg *gonats.Msg) {
	tenantID := extractTenantID(ctx)
	data, err := decodePayload(msg)
	if err != nil {
		respondErr(msg, err)
		return
	}
	incidentID, _ := data["incident_id"].(string)
	page := intFromMap(data, "page", 1)
	pageSize := intFromMap(data, "page_size", 20)
	result, err := h.collabSvc.ListConversations(ctx, tenantID, incidentID, page, pageSize)
	respondResult(msg, result, err)
}

// handleWorklogAdd handles adding a worklog entry.
func (h *Handler) handleWorklogAdd(ctx context.Context, msg *gonats.Msg) {
	tenantID := extractTenantID(ctx)
	data, err := decodePayload(msg)
	if err != nil {
		respondErr(msg, err)
		return
	}
	result, err := h.collabSvc.AddWorklog(ctx, tenantID, data)
	respondResult(msg, result, err)
}

// handleWorklogEdit handles editing a worklog entry.
func (h *Handler) handleWorklogEdit(ctx context.Context, msg *gonats.Msg) {
	tenantID := extractTenantID(ctx)
	data, err := decodePayload(msg)
	if err != nil {
		respondErr(msg, err)
		return
	}
	entryID, _ := data["id"].(string)
	delete(data, "id")
	result, err := h.collabSvc.EditWorklog(ctx, tenantID, entryID, data)
	respondResult(msg, result, err)
}

// handleWorklogDelete handles deleting a worklog entry.
func (h *Handler) handleWorklogDelete(ctx context.Context, msg *gonats.Msg) {
	tenantID := extractTenantID(ctx)
	data, err := decodePayload(msg)
	if err != nil {
		respondErr(msg, err)
		return
	}
	entryID, _ := data["id"].(string)
	if deleteErr := h.collabSvc.DeleteWorklog(ctx, tenantID, entryID); deleteErr != nil {
		respondErr(msg, deleteErr)
		return
	}
	natspkg.RespondSuccess(msg, map[string]interface{}{"deleted": true})
}

// handleWorklogList handles listing worklogs for an incident.
func (h *Handler) handleWorklogList(ctx context.Context, msg *gonats.Msg) {
	tenantID := extractTenantID(ctx)
	data, err := decodePayload(msg)
	if err != nil {
		respondErr(msg, err)
		return
	}
	incidentID, _ := data["incident_id"].(string)
	page := intFromMap(data, "page", 1)
	pageSize := intFromMap(data, "page_size", 20)
	result, err := h.collabSvc.ListWorklogs(ctx, tenantID, incidentID, page, pageSize)
	respondResult(msg, result, err)
}

// handleWatcherAdd handles adding a watcher to an incident.
func (h *Handler) handleWatcherAdd(ctx context.Context, msg *gonats.Msg) {
	tenantID := extractTenantID(ctx)
	data, err := decodePayload(msg)
	if err != nil {
		respondErr(msg, err)
		return
	}
	incidentID, _ := data["incident_id"].(string)
	userID, _ := data["user_id"].(string)
	result, err := h.collabSvc.AddWatcher(ctx, tenantID, incidentID, userID)
	respondResult(msg, result, err)
}

// handleWatcherRemove handles removing a watcher from an incident.
func (h *Handler) handleWatcherRemove(ctx context.Context, msg *gonats.Msg) {
	tenantID := extractTenantID(ctx)
	data, err := decodePayload(msg)
	if err != nil {
		respondErr(msg, err)
		return
	}
	incidentID, _ := data["incident_id"].(string)
	userID, _ := data["user_id"].(string)
	if removeErr := h.collabSvc.RemoveWatcher(ctx, tenantID, incidentID, userID); removeErr != nil {
		respondErr(msg, removeErr)
		return
	}
	natspkg.RespondSuccess(msg, map[string]interface{}{"removed": true})
}

// handleWatcherList handles listing watchers for an incident.
func (h *Handler) handleWatcherList(ctx context.Context, msg *gonats.Msg) {
	tenantID := extractTenantID(ctx)
	data, err := decodePayload(msg)
	if err != nil {
		respondErr(msg, err)
		return
	}
	incidentID, _ := data["incident_id"].(string)
	result, err := h.collabSvc.ListWatchers(ctx, tenantID, incidentID)
	respondResult(msg, result, err)
}
