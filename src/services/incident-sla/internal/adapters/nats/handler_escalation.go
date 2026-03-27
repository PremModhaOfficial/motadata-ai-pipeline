// Package nats implements escalation rule NATS RPC handlers.
// [traces-to: US-INC-05.3.01]
// [traces-to: US-INC-05.3.02]
// [traces-to: US-INC-05.3.03]
// [traces-to: US-INC-05.3.09]
package nats

import (
	"context"
	"encoding/json"

	"github.com/google/uuid"
	"github.com/nats-io/nats.go"

	"github.com/motadata/platform/pkg/sdk/response"
)

func (h *Handler) handleCreateEscRule(msg *nats.Msg) {
	tenantID, schemaName, _ := extractContext(msg)
	if schemaName == "" {
		respond(msg, response.FailFromError(errMissingTenant))
		return
	}

	result, err := h.escalation.Create(context.Background(), schemaName, tenantID, msg.Data)
	if err != nil {
		respond(msg, response.FailFromError(err))
		return
	}
	respond(msg, response.OK(json.RawMessage(result)))
}

func (h *Handler) handleGetEscRule(msg *nats.Msg) {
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

	rule, err := h.escalation.Get(context.Background(), schemaName, id)
	if err != nil {
		respond(msg, response.FailFromError(err))
		return
	}
	respond(msg, response.OK(rule))
}

func (h *Handler) handleUpdateEscRule(msg *nats.Msg) {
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

	result, err := h.escalation.Update(context.Background(), schemaName, id, msg.Data)
	if err != nil {
		respond(msg, response.FailFromError(err))
		return
	}
	respond(msg, response.OK(json.RawMessage(result)))
}

func (h *Handler) handleDeleteEscRule(msg *nats.Msg) {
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

	if err := h.escalation.Delete(context.Background(), schemaName, id, req.Version); err != nil {
		respond(msg, response.FailFromError(err))
		return
	}
	respond(msg, response.OK(nil))
}

func (h *Handler) handleListEscRules(msg *nats.Msg) {
	_, schemaName, _ := extractContext(msg)
	if schemaName == "" {
		respond(msg, response.FailFromError(errMissingTenant))
		return
	}

	data, err := h.escalation.List(context.Background(), schemaName, msg.Data)
	if err != nil {
		respond(msg, response.FailFromError(err))
		return
	}
	respond(msg, response.OK(json.RawMessage(data)))
}
