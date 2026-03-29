// Package nats provides task NATS request handlers.
// [traces-to: US-INC-04.4.01, US-INC-04.4.02, US-INC-04.4.03, US-INC-04.4.04]
// [traces-to: US-INC-04.4.05, US-INC-04.4.06, US-INC-04.4.07]
package nats

import (
	"context"

	gonats "github.com/nats-io/nats.go"

	natspkg "github.com/motadata/platform/pkg/nats"
)

// handleTaskCreate handles task creation requests.
func (h *Handler) handleTaskCreate(ctx context.Context, msg *gonats.Msg) {
	tenantID := extractTenantID(ctx)
	data, err := decodePayload(msg)
	if err != nil {
		respondErr(msg, err)
		return
	}
	result, err := h.taskSvc.CreateTask(ctx, tenantID, data)
	respondResult(msg, result, err)
}

// handleTaskUpdate handles task update requests.
func (h *Handler) handleTaskUpdate(ctx context.Context, msg *gonats.Msg) {
	tenantID := extractTenantID(ctx)
	data, err := decodePayload(msg)
	if err != nil {
		respondErr(msg, err)
		return
	}
	taskID, _ := data["id"].(string)
	delete(data, "id")
	result, err := h.taskSvc.UpdateTask(ctx, tenantID, taskID, data)
	respondResult(msg, result, err)
}

// handleTaskDelete handles task deletion requests.
func (h *Handler) handleTaskDelete(ctx context.Context, msg *gonats.Msg) {
	tenantID := extractTenantID(ctx)
	data, err := decodePayload(msg)
	if err != nil {
		respondErr(msg, err)
		return
	}
	taskID, _ := data["id"].(string)
	if deleteErr := h.taskSvc.DeleteTask(ctx, tenantID, taskID); deleteErr != nil {
		respondErr(msg, deleteErr)
		return
	}
	natspkg.RespondSuccess(msg, map[string]interface{}{"deleted": true})
}

// handleTaskTransition handles task status transition requests.
func (h *Handler) handleTaskTransition(ctx context.Context, msg *gonats.Msg) {
	tenantID := extractTenantID(ctx)
	data, err := decodePayload(msg)
	if err != nil {
		respondErr(msg, err)
		return
	}
	taskID, _ := data["id"].(string)
	newStatus, _ := data["status"].(string)
	result, err := h.taskSvc.TransitionTask(ctx, tenantID, taskID, newStatus)
	respondResult(msg, result, err)
}

// handleTaskList handles task list requests.
func (h *Handler) handleTaskList(ctx context.Context, msg *gonats.Msg) {
	tenantID := extractTenantID(ctx)
	data, err := decodePayload(msg)
	if err != nil {
		respondErr(msg, err)
		return
	}
	incidentID, _ := data["incident_id"].(string)
	page := intFromMap(data, "page", 1)
	pageSize := intFromMap(data, "page_size", 20)
	result, err := h.taskSvc.ListTasks(ctx, tenantID, incidentID, page, pageSize)
	respondResult(msg, result, err)
}
