// Package nats implements business hours NATS RPC handlers.
// [traces-to: US-INC-05.0.01]
// [traces-to: US-INC-05.0.02]
// [traces-to: US-INC-05.0.04]
// [traces-to: US-INC-05.0.05]
// [traces-to: US-INC-05.0.06]
package nats

import (
	"context"
	"encoding/json"
	"log/slog"

	"github.com/google/uuid"
	"github.com/nats-io/nats.go"

	"github.com/motadata/platform/pkg/sdk/response"
)

func (h *Handler) handleCreateBH(msg *nats.Msg) {
	tenantID, schemaName, _ := extractContext(msg)
	if schemaName == "" {
		respond(msg, response.FailFromError(errMissingTenant))
		return
	}

	result, err := h.bh.CreateSchedule(context.Background(), schemaName, tenantID, msg.Data)
	if err != nil {
		slog.Error("create business hours failed", "error", err)
		respond(msg, response.FailFromError(err))
		return
	}
	respond(msg, response.OK(json.RawMessage(result)))
}

func (h *Handler) handleGetBH(msg *nats.Msg) {
	_, schemaName, _ := extractContext(msg)
	if schemaName == "" {
		respond(msg, response.FailFromError(errMissingTenant))
		return
	}

	var req struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal(msg.Data, &req); err != nil {
		respond(msg, response.FailFromError(err))
		return
	}

	id, err := uuid.Parse(req.ID)
	if err != nil {
		respond(msg, response.FailFromError(err))
		return
	}

	bh, err := h.bh.GetSchedule(context.Background(), schemaName, id)
	if err != nil {
		respond(msg, response.FailFromError(err))
		return
	}
	respond(msg, response.OK(bh))
}

func (h *Handler) handleUpdateBH(msg *nats.Msg) {
	_, schemaName, _ := extractContext(msg)
	if schemaName == "" {
		respond(msg, response.FailFromError(errMissingTenant))
		return
	}

	var req struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal(msg.Data, &req); err != nil {
		respond(msg, response.FailFromError(err))
		return
	}

	id, err := uuid.Parse(req.ID)
	if err != nil {
		respond(msg, response.FailFromError(err))
		return
	}

	result, err := h.bh.UpdateSchedule(context.Background(), schemaName, id, msg.Data)
	if err != nil {
		respond(msg, response.FailFromError(err))
		return
	}
	respond(msg, response.OK(json.RawMessage(result)))
}

func (h *Handler) handleDeleteBH(msg *nats.Msg) {
	_, schemaName, _ := extractContext(msg)
	if schemaName == "" {
		respond(msg, response.FailFromError(errMissingTenant))
		return
	}

	var req struct {
		ID      string `json:"id"`
		Version int    `json:"version"`
	}
	if err := json.Unmarshal(msg.Data, &req); err != nil {
		respond(msg, response.FailFromError(err))
		return
	}

	id, err := uuid.Parse(req.ID)
	if err != nil {
		respond(msg, response.FailFromError(err))
		return
	}

	if err := h.bh.DeleteSchedule(context.Background(), schemaName, id, req.Version); err != nil {
		respond(msg, response.FailFromError(err))
		return
	}
	respond(msg, response.OK(nil))
}

func (h *Handler) handleListBH(msg *nats.Msg) {
	_, schemaName, _ := extractContext(msg)
	if schemaName == "" {
		respond(msg, response.FailFromError(errMissingTenant))
		return
	}

	data, err := h.bh.ListSchedules(context.Background(), schemaName, msg.Data)
	if err != nil {
		respond(msg, response.FailFromError(err))
		return
	}
	respond(msg, response.OK(json.RawMessage(data)))
}

func (h *Handler) handleCreateHoliday(msg *nats.Msg) {
	tenantID, schemaName, _ := extractContext(msg)
	if schemaName == "" {
		respond(msg, response.FailFromError(errMissingTenant))
		return
	}

	result, err := h.bh.CreateHoliday(context.Background(), schemaName, tenantID, msg.Data)
	if err != nil {
		slog.Error("create holiday failed", "error", err)
		respond(msg, response.FailFromError(err))
		return
	}
	respond(msg, response.OK(json.RawMessage(result)))
}

func (h *Handler) handleDeleteHoliday(msg *nats.Msg) {
	_, schemaName, _ := extractContext(msg)
	if schemaName == "" {
		respond(msg, response.FailFromError(errMissingTenant))
		return
	}

	var req struct {
		ID      string `json:"id"`
		Version int    `json:"version"`
	}
	if err := json.Unmarshal(msg.Data, &req); err != nil {
		respond(msg, response.FailFromError(err))
		return
	}

	id, err := uuid.Parse(req.ID)
	if err != nil {
		respond(msg, response.FailFromError(err))
		return
	}

	if err := h.bh.DeleteHoliday(context.Background(), schemaName, id, req.Version); err != nil {
		respond(msg, response.FailFromError(err))
		return
	}
	respond(msg, response.OK(nil))
}

func (h *Handler) handleListHolidays(msg *nats.Msg) {
	_, schemaName, _ := extractContext(msg)
	if schemaName == "" {
		respond(msg, response.FailFromError(errMissingTenant))
		return
	}

	var req struct {
		ScheduleID string `json:"schedule_id"`
	}
	if err := json.Unmarshal(msg.Data, &req); err != nil {
		respond(msg, response.FailFromError(err))
		return
	}

	scheduleID, err := uuid.Parse(req.ScheduleID)
	if err != nil {
		respond(msg, response.FailFromError(err))
		return
	}

	data, err := h.bh.ListHolidays(context.Background(), schemaName, scheduleID, msg.Data)
	if err != nil {
		respond(msg, response.FailFromError(err))
		return
	}
	respond(msg, response.OK(json.RawMessage(data)))
}
