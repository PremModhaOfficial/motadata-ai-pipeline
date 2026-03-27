// Package nats implements SLA target NATS RPC handlers.
// [traces-to: US-INC-05.0.03]
package nats

import (
	"context"
	"encoding/json"

	"github.com/google/uuid"
	"github.com/nats-io/nats.go"

	"github.com/motadata/platform/pkg/sdk/response"
)

func (h *Handler) handleCreateTarget(msg *nats.Msg) {
	tenantID, schemaName, _ := extractContext(msg)
	if schemaName == "" {
		respond(msg, response.FailFromError(errMissingTenant))
		return
	}

	result, err := h.targets.Create(context.Background(), schemaName, tenantID, msg.Data)
	if err != nil {
		respond(msg, response.FailFromError(err))
		return
	}
	respond(msg, response.OK(json.RawMessage(result)))
}

func (h *Handler) handleGetTarget(msg *nats.Msg) {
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

	target, err := h.targets.Get(context.Background(), schemaName, id)
	if err != nil {
		respond(msg, response.FailFromError(err))
		return
	}
	respond(msg, response.OK(target))
}

func (h *Handler) handleUpdateTarget(msg *nats.Msg) {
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

	result, err := h.targets.Update(context.Background(), schemaName, id, msg.Data)
	if err != nil {
		respond(msg, response.FailFromError(err))
		return
	}
	respond(msg, response.OK(json.RawMessage(result)))
}

func (h *Handler) handleListTargets(msg *nats.Msg) {
	_, schemaName, _ := extractContext(msg)
	if schemaName == "" {
		respond(msg, response.FailFromError(errMissingTenant))
		return
	}

	data, err := h.targets.List(context.Background(), schemaName, msg.Data)
	if err != nil {
		respond(msg, response.FailFromError(err))
		return
	}
	respond(msg, response.OK(json.RawMessage(data)))
}
