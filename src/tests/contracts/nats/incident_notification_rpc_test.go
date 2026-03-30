//go:build contract

// Package nats_contracts — Incident and Notification service RPC contract tests.
// Covers gateway→incident, incident→notification cross-service request-reply patterns.
// [traces-to: ALL]
package nats_contracts_test

import (
	"testing"
	"time"

	"github.com/google/uuid"
	gonats "github.com/nats-io/nats.go"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/vmihailenco/msgpack/v5"

	"github.com/motadata/platform/tests/contracts/helpers"
)

// ─────────────────────────────────────────────────────────────────────────────
// Gateway → Incident Service RPC contract
// ─────────────────────────────────────────────────────────────────────────────

func TestGatewayIncident_CreateIncident_RequestReplyContract(t *testing.T) {
	t.Parallel()

	url := helpers.StartEmbeddedNATS(t)
	nc := helpers.ConnectNATS(t, url)
	tc := helpers.NewTenantContextFixed("def67890", uuid.New().String())

	subject := helpers.BuildSubject(tc.TenantID, "incident", "incident", "create")

	type CreateIncidentReq struct {
		RequestID   string `msgpack:"request_id"`
		TenantID    string `msgpack:"tenant_id"`
		ActorID     string `msgpack:"actor_id"`
		Title       string `msgpack:"title"`
		Description string `msgpack:"description"`
		Priority    string `msgpack:"priority"`
	}

	type IncidentData struct {
		ID       string `msgpack:"id"`
		Title    string `msgpack:"title"`
		Priority string `msgpack:"priority"`
		Status   string `msgpack:"status"`
	}

	helpers.RegisterRPCHandler(t, nc, subject, "incident-incident-create", func(msg *gonats.Msg) {
		var req CreateIncidentReq
		if err := msgpack.Unmarshal(msg.Data, &req); err != nil {
			helpers.RespondMsgPack(t, msg, &helpers.NATSResponse{
				Success: false,
				Error:   &helpers.NATSError{Code: "VALIDATION_ERROR", Message: err.Error()},
			})
			return
		}

		helpers.RespondMsgPack(t, msg, &helpers.NATSResponse{
			RequestID: req.RequestID,
			Success:   true,
			Data: &IncidentData{
				ID:       uuid.New().String(),
				Title:    req.Title,
				Priority: req.Priority,
				Status:   "open",
			},
		})
	})

	reqPayload := helpers.MarshalMsgPack(t, &CreateIncidentReq{
		RequestID:   tc.RequestID,
		TenantID:    tc.TenantID,
		ActorID:     tc.ActorID,
		Title:       "Network outage in DC1",
		Description: "All switches in rack 12 are down",
		Priority:    "critical",
	})

	reply := helpers.RequestReply(t, nc, subject, reqPayload, 5*time.Second)

	var resp helpers.NATSResponse
	helpers.UnmarshalMsgPack(t, reply.Data, &resp)

	assert.True(t, resp.Success)
	assert.Nil(t, resp.Error)
}

func TestGatewayIncident_TransitionStatus_RequestReplyContract(t *testing.T) {
	t.Parallel()

	url := helpers.StartEmbeddedNATS(t)
	nc := helpers.ConnectNATS(t, url)
	tc := helpers.NewTenantContextFixed("def67890", uuid.New().String())

	subject := helpers.BuildSubject(tc.TenantID, "incident", "incident", "transition")

	helpers.RegisterRPCHandler(t, nc, subject, "incident-incident-transition", func(msg *gonats.Msg) {
		var req map[string]interface{}
		if err := msgpack.Unmarshal(msg.Data, &req); err != nil {
			helpers.RespondMsgPack(t, msg, &helpers.NATSResponse{
				Success: false,
				Error:   &helpers.NATSError{Code: "VALIDATION_ERROR", Message: err.Error()},
			})
			return
		}

		helpers.RespondMsgPack(t, msg, &helpers.NATSResponse{
			RequestID: tc.RequestID,
			Success:   true,
			Data: map[string]interface{}{
				"id":     req["incident_id"],
				"status": req["new_status"],
			},
		})
	})

	reqPayload := helpers.MarshalMsgPack(t, map[string]interface{}{
		"request_id":  tc.RequestID,
		"tenant_id":   tc.TenantID,
		"actor_id":    tc.ActorID,
		"incident_id": uuid.New().String(),
		"new_status":  "resolved",
		"note":        "Issue resolved — replaced faulty cable",
	})

	reply := helpers.RequestReply(t, nc, subject, reqPayload, 5*time.Second)

	var resp helpers.NATSResponse
	helpers.UnmarshalMsgPack(t, reply.Data, &resp)

	assert.True(t, resp.Success)
}

// ─────────────────────────────────────────────────────────────────────────────
// Incident Service → Notification Service RPC contract
// ─────────────────────────────────────────────────────────────────────────────

func TestIncidentNotification_WatcherNotificationRequest_Contract(t *testing.T) {
	t.Parallel()

	url := helpers.StartEmbeddedNATS(t)
	nc := helpers.ConnectNATS(t, url)
	tc := helpers.NewTenantContextFixed("ghi11111", uuid.New().String())

	subject := helpers.BuildSubject(tc.TenantID, "notification", "email", "send")

	type SendNotificationReq struct {
		RequestID  string                 `msgpack:"request_id"`
		TenantID   string                 `msgpack:"tenant_id"`
		TemplateID string                 `msgpack:"template_id"`
		Recipients []string               `msgpack:"recipients"`
		Variables  map[string]interface{} `msgpack:"variables"`
	}

	helpers.RegisterRPCHandler(t, nc, subject, "notification-email-send", func(msg *gonats.Msg) {
		var req SendNotificationReq
		if err := msgpack.Unmarshal(msg.Data, &req); err != nil {
			helpers.RespondMsgPack(t, msg, &helpers.NATSResponse{
				Success: false,
				Error:   &helpers.NATSError{Code: "VALIDATION_ERROR", Message: err.Error()},
			})
			return
		}

		require.NotEmpty(t, req.TenantID, "notification request must include tenant_id")
		require.NotEmpty(t, req.TemplateID, "notification request must include template_id")
		require.NotEmpty(t, req.Recipients, "notification request must include recipients")

		helpers.RespondMsgPack(t, msg, &helpers.NATSResponse{
			RequestID: req.RequestID,
			Success:   true,
			Data:      map[string]interface{}{"sent": true, "count": len(req.Recipients)},
		})
	})

	reqPayload := helpers.MarshalMsgPack(t, &SendNotificationReq{
		RequestID:  tc.RequestID,
		TenantID:   tc.TenantID,
		TemplateID: uuid.New().String(),
		Recipients: []string{"watcher1@acme.com", "watcher2@acme.com"},
		Variables: map[string]interface{}{
			"incident_id":    uuid.New().String(),
			"incident_title": "Storage RAID failure",
			"priority":       "critical",
		},
	})

	reply := helpers.RequestReply(t, nc, subject, reqPayload, 5*time.Second)

	var resp helpers.NATSResponse
	helpers.UnmarshalMsgPack(t, reply.Data, &resp)

	assert.True(t, resp.Success)
}
