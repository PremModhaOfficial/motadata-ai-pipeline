//go:build contract

// Package nats_contracts — SLA RPC and watcher notification event contracts.
// [traces-to: ALL]
package nats_contracts_test

import (
	"testing"
	"time"

	"github.com/google/uuid"
	gonats "github.com/nats-io/nats.go"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/motadata/platform/tests/contracts/helpers"
)

// ─────────────────────────────────────────────────────────────────────────────
// SLA Service RPC contract (gateway → sla-service)
// ─────────────────────────────────────────────────────────────────────────────

func TestSLAService_GetPolicy_RequestReplyContract(t *testing.T) {
	t.Parallel()

	url := helpers.StartEmbeddedNATS(t)
	nc := helpers.ConnectNATS(t, url)
	tc := helpers.NewTenantContextFixed("sla-rpc-tid", uuid.New().String())

	subject := helpers.BuildSubject(tc.TenantID, "sla", "policy", "get")

	type SLAPolicyData struct {
		ID              string `msgpack:"id"`
		Name            string `msgpack:"name"`
		ResponseTimeMin int    `msgpack:"response_time_minutes"`
		ResolutionTimeH int    `msgpack:"resolution_time_hours"`
		Priority        string `msgpack:"priority"`
	}

	helpers.RegisterRPCHandler(t, nc, subject, "sla-policy-get", func(msg *gonats.Msg) {
		helpers.RespondMsgPack(t, msg, &helpers.NATSResponse{
			RequestID: tc.RequestID,
			Success:   true,
			Data: &SLAPolicyData{
				ID:              uuid.New().String(),
				Name:            "Standard SLA",
				ResponseTimeMin: 60,
				ResolutionTimeH: 8,
				Priority:        "high",
			},
		})
	})

	reqPayload := helpers.MarshalMsgPack(t, map[string]interface{}{
		"request_id": tc.RequestID,
		"tenant_id":  tc.TenantID,
	})

	reply := helpers.RequestReply(t, nc, subject, reqPayload, 5*time.Second)

	var resp helpers.NATSResponse
	helpers.UnmarshalMsgPack(t, reply.Data, &resp)

	assert.True(t, resp.Success)
	assert.Nil(t, resp.Error)
}

// ─────────────────────────────────────────────────────────────────────────────
// Watcher notification event contract
// ─────────────────────────────────────────────────────────────────────────────

func TestWatcherNotification_EventSchema_MsgPackContract(t *testing.T) {
	t.Parallel()

	type WatcherNotificationPayload struct {
		IncidentID    string   `msgpack:"incident_id"`
		IncidentTitle string   `msgpack:"incident_title"`
		EventType     string   `msgpack:"notification_event_type"`
		WatcherEmails []string `msgpack:"watcher_emails"`
	}

	payload := &WatcherNotificationPayload{
		IncidentID:    uuid.New().String(),
		IncidentTitle: "Production database down",
		EventType:     "status_changed",
		WatcherEmails: []string{"alice@example.com", "bob@example.com"},
	}

	event := &helpers.NATSEvent{
		EventID:   uuid.New().String(),
		EventType: "incident.watcher.notification_requested",
		TenantID:  "watcher-test-tid",
		ActorID:   uuid.New().String(),
		Timestamp: time.Now().UTC().Format(time.RFC3339),
		Payload:   payload,
	}

	data := helpers.MarshalMsgPack(t, event)

	var decoded helpers.NATSEvent
	helpers.UnmarshalMsgPack(t, data, &decoded)

	assert.Equal(t, "incident.watcher.notification_requested", decoded.EventType)

	payloadData := helpers.MarshalMsgPack(t, decoded.Payload)
	var decodedPayload WatcherNotificationPayload
	helpers.UnmarshalMsgPack(t, payloadData, &decodedPayload)

	assert.Equal(t, payload.IncidentID, decodedPayload.IncidentID)
	assert.Len(t, decodedPayload.WatcherEmails, 2)
}

// ─────────────────────────────────────────────────────────────────────────────
// Identity user created event (notification consumer perspective)
// ─────────────────────────────────────────────────────────────────────────────

func TestIdentityUserCreated_EventSchema_MsgPackContract(t *testing.T) {
	t.Parallel()

	type UserCreatedPayload struct {
		UserID       string `msgpack:"user_id"`
		Email        string `msgpack:"email"`
		Name         string `msgpack:"name"`
		TempPassword string `msgpack:"temp_password"`
	}

	payload := &UserCreatedPayload{
		UserID:       uuid.New().String(),
		Email:        "newuser@example.com",
		Name:         "New User",
		TempPassword: "TempPass123!",
	}

	event := &helpers.NATSEvent{
		EventID:   uuid.New().String(),
		EventType: "identity.user.created",
		TenantID:  "identity-test-tid",
		ActorID:   uuid.New().String(),
		Timestamp: time.Now().UTC().Format(time.RFC3339),
		Payload:   payload,
	}

	data := helpers.MarshalMsgPack(t, event)

	var decoded helpers.NATSEvent
	helpers.UnmarshalMsgPack(t, data, &decoded)

	assert.Equal(t, "identity.user.created", decoded.EventType)

	payloadData := helpers.MarshalMsgPack(t, decoded.Payload)
	var decodedPayload UserCreatedPayload
	helpers.UnmarshalMsgPack(t, payloadData, &decodedPayload)

	assert.Equal(t, "newuser@example.com", decodedPayload.Email)
	assert.NotEmpty(t, decodedPayload.TempPassword)

	// Verify this is not empty — needed by notification service to send welcome email
	require.NotEmpty(t, decodedPayload.UserID)
}
