// Package nats implements SLA timer NATS RPC handlers.
// [traces-to: US-INC-05.1.05]
// [traces-to: US-INC-05.2.06]
package nats

import (
	"context"
	"encoding/json"

	"github.com/google/uuid"
	"github.com/nats-io/nats.go"

	"github.com/motadata/platform/pkg/sdk/response"
)

func (h *Handler) handleGetTimer(msg *nats.Msg) {
	_, schemaName, _ := extractContext(msg)
	if schemaName == "" {
		respond(msg, response.FailFromError(errMissingTenant))
		return
	}

	var req struct {
		IncidentID string `json:"incident_id"`
		SLAType    string `json:"sla_type"`
	}
	if err := json.Unmarshal(msg.Data, &req); err != nil {
		respond(msg, response.FailFromError(err))
		return
	}

	incidentID, err := uuid.Parse(req.IncidentID)
	if err != nil {
		respond(msg, response.FailFromError(err))
		return
	}

	status, err := h.timers.GetTimerStatus(context.Background(), schemaName, incidentID, req.SLAType)
	if err != nil {
		respond(msg, response.FailFromError(err))
		return
	}
	respond(msg, response.OK(status))
}
