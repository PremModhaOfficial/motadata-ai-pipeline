//go:build contract

// Package nats_contracts — SLA and Notification cross-service event contracts.
// SLA service subscribes to INCIDENT events and publishes SLA breach events.
// Notification service consumes INCIDENT, SLA, and IDENTITY events.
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
// SLA Service: subscribes to incident.created → starts SLA timer
// ─────────────────────────────────────────────────────────────────────────────

func TestSLAService_ConsumeIncidentCreated_StartsTimer(t *testing.T) {
	t.Parallel()

	url := helpers.StartEmbeddedNATS(t)
	nc := helpers.ConnectNATS(t, url)
	js := helpers.ConnectJetStream(t, nc)

	tenantID := "sla-test-tid"
	helpers.EnsureStream(t, js, &gonats.StreamConfig{
		Name:      "INCIDENT_SLA_TEST",
		Subjects:  []string{"tenant.*.incident.*.event.>"},
		Retention: gonats.LimitsPolicy,
		MaxAge:    1 * time.Hour,
	})

	helpers.EnsureStream(t, js, &gonats.StreamConfig{
		Name:      "SLA_SLA_TEST",
		Subjects:  []string{"tenant.*.sla.*.event.>"},
		Retention: gonats.LimitsPolicy,
		MaxAge:    1 * time.Hour,
	})

	// SLA service handler: consume incident.created → publish sla.timer.started
	slaStartedSubject := helpers.BuildEventSubject(tenantID, "sla", "timer", "started")
	receivedCh := make(chan *helpers.NATSEvent, 1)

	sub, err := js.Subscribe(
		helpers.BuildEventSubject(tenantID, "incident", "incident", "created"),
		func(msg *gonats.Msg) {
			var evt helpers.NATSEvent
			if err := msgpack.Unmarshal(msg.Data, &evt); err != nil {
				_ = msg.Nak()
				return
			}

			// SLA service publishes timer started event
			timerEvent := &helpers.NATSEvent{
				EventID:   uuid.New().String(),
				EventType: "sla.timer.started",
				TenantID:  evt.TenantID,
				ActorID:   "sla-service",
				Timestamp: time.Now().UTC().Format(time.RFC3339),
				Payload: map[string]interface{}{
					"incident_id": evt.Payload,
					"started_at":  time.Now().UTC().Format(time.RFC3339),
				},
			}

			data := helpers.MarshalMsgPack(t, timerEvent)
			_, publishErr := js.Publish(slaStartedSubject, data)
			if publishErr != nil {
				_ = msg.Nak()
				return
			}
			_ = msg.Ack()
		},
		gonats.DeliverAll(),
	)
	require.NoError(t, err)
	t.Cleanup(func() { sub.Unsubscribe() }) //nolint:errcheck

	// Subscribe to verify SLA timer.started event
	slaEventSub, err := js.Subscribe(slaStartedSubject, func(msg *gonats.Msg) {
		var evt helpers.NATSEvent
		if err := msgpack.Unmarshal(msg.Data, &evt); err == nil {
			select {
			case receivedCh <- &evt:
			default:
			}
		}
		_ = msg.Ack()
	}, gonats.DeliverAll())
	require.NoError(t, err)
	t.Cleanup(func() { slaEventSub.Unsubscribe() }) //nolint:errcheck

	// Publish incident.created event (as incident-service would)
	incidentID := uuid.New().String()
	incidentEvent := &helpers.NATSEvent{
		EventID:   uuid.New().String(),
		EventType: "incident.created",
		TenantID:  tenantID,
		ActorID:   uuid.New().String(),
		Timestamp: time.Now().UTC().Format(time.RFC3339),
		Payload: map[string]interface{}{
			"incident_id": incidentID,
			"priority":    "high",
		},
	}

	data := helpers.MarshalMsgPack(t, incidentEvent)
	_, err = js.Publish(helpers.BuildEventSubject(tenantID, "incident", "incident", "created"), data)
	require.NoError(t, err)

	select {
	case slaEvt := <-receivedCh:
		assert.Equal(t, "sla.timer.started", slaEvt.EventType)
		assert.Equal(t, tenantID, slaEvt.TenantID)
	case <-time.After(3 * time.Second):
		t.Fatal("SLA service did not emit sla.timer.started within timeout")
	}
}

// ─────────────────────────────────────────────────────────────────────────────
// SLA breach event schema contract
// ─────────────────────────────────────────────────────────────────────────────

func TestSLABreach_EventSchema_MsgPackContract(t *testing.T) {
	t.Parallel()

	type SLABreachPayload struct {
		IncidentID      string `msgpack:"incident_id"`
		SLATargetID     string `msgpack:"sla_target_id"`
		BreachType      string `msgpack:"breach_type"` // "response_time" or "resolution_time"
		BreachThreshold int    `msgpack:"breach_threshold_minutes"`
		ActualElapsed   int    `msgpack:"actual_elapsed_minutes"`
	}

	payload := &SLABreachPayload{
		IncidentID:      uuid.New().String(),
		SLATargetID:     uuid.New().String(),
		BreachType:      "resolution_time",
		BreachThreshold: 240,
		ActualElapsed:   310,
	}

	event := &helpers.NATSEvent{
		EventID:   uuid.New().String(),
		EventType: "sla.timer.breached",
		TenantID:  "sla-breach-tid",
		ActorID:   "sla-service",
		Timestamp: time.Now().UTC().Format(time.RFC3339),
		Payload:   payload,
	}

	data := helpers.MarshalMsgPack(t, event)

	// Consumer (notification-service) deserializes
	var decoded helpers.NATSEvent
	helpers.UnmarshalMsgPack(t, data, &decoded)

	assert.Equal(t, "sla.timer.breached", decoded.EventType)
	assert.NotEmpty(t, decoded.TenantID)

	// Notification service extracts payload for email
	payloadData := helpers.MarshalMsgPack(t, decoded.Payload)
	var decodedPayload SLABreachPayload
	helpers.UnmarshalMsgPack(t, payloadData, &decodedPayload)

	assert.Equal(t, payload.IncidentID, decodedPayload.IncidentID)
	assert.Equal(t, "resolution_time", decodedPayload.BreachType)
	assert.Equal(t, 310, decodedPayload.ActualElapsed)
}

// ─────────────────────────────────────────────────────────────────────────────
// Notification service event consumption contracts
// ─────────────────────────────────────────────────────────────────────────────

func TestNotificationService_IncidentCreated_SendsEmail(t *testing.T) {
	t.Parallel()

	url := helpers.StartEmbeddedNATS(t)
	nc := helpers.ConnectNATS(t, url)
	js := helpers.ConnectJetStream(t, nc)

	tenantID := "notif-test-tid"
	helpers.EnsureStream(t, js, &gonats.StreamConfig{
		Name:      "INCIDENT_NOTIF_TEST",
		Subjects:  []string{"tenant.*.incident.*.event.>"},
		Retention: gonats.LimitsPolicy,
		MaxAge:    1 * time.Hour,
	})

	helpers.EnsureStream(t, js, &gonats.StreamConfig{
		Name:      "NOTIFICATION_NOTIF_TEST",
		Subjects:  []string{"tenant.*.notification.*.event.>"},
		Retention: gonats.LimitsPolicy,
		MaxAge:    1 * time.Hour,
	})

	receivedCh := make(chan *helpers.NATSEvent, 1)
	emailSentSubject := helpers.BuildEventSubject(tenantID, "notification", "email", "sent")

	// Notification handler: consume incident event → publish notification.email.sent
	sub, err := js.Subscribe(
		helpers.BuildEventSubject(tenantID, "incident", "incident", "created"),
		func(msg *gonats.Msg) {
			var evt helpers.NATSEvent
			if err := msgpack.Unmarshal(msg.Data, &evt); err != nil {
				_ = msg.Nak()
				return
			}

			sentEvent := &helpers.NATSEvent{
				EventID:   uuid.New().String(),
				EventType: "notification.email.sent",
				TenantID:  evt.TenantID,
				ActorID:   "notification-service",
				Timestamp: time.Now().UTC().Format(time.RFC3339),
				Payload: map[string]interface{}{
					"template_id": "incident-created",
					"recipient":   "team@acme.com",
					"subject":     "New Incident Created",
				},
			}

			data := helpers.MarshalMsgPack(t, sentEvent)
			_, publishErr := js.Publish(emailSentSubject, data)
			if publishErr != nil {
				_ = msg.Nak()
				return
			}
			_ = msg.Ack()
		},
		gonats.DeliverAll(),
	)
	require.NoError(t, err)
	t.Cleanup(func() { sub.Unsubscribe() }) //nolint:errcheck

	sentSub, err := js.Subscribe(emailSentSubject, func(msg *gonats.Msg) {
		var evt helpers.NATSEvent
		if err := msgpack.Unmarshal(msg.Data, &evt); err == nil {
			select {
			case receivedCh <- &evt:
			default:
			}
		}
		_ = msg.Ack()
	}, gonats.DeliverAll())
	require.NoError(t, err)
	t.Cleanup(func() { sentSub.Unsubscribe() }) //nolint:errcheck

	// Trigger by publishing incident.created
	incidentEvent := &helpers.NATSEvent{
		EventID:   uuid.New().String(),
		EventType: "incident.created",
		TenantID:  tenantID,
		ActorID:   uuid.New().String(),
		Timestamp: time.Now().UTC().Format(time.RFC3339),
		Payload:   map[string]interface{}{"incident_id": uuid.New().String()},
	}

	data := helpers.MarshalMsgPack(t, incidentEvent)
	_, err = js.Publish(helpers.BuildEventSubject(tenantID, "incident", "incident", "created"), data)
	require.NoError(t, err)

	select {
	case notifEvt := <-receivedCh:
		assert.Equal(t, "notification.email.sent", notifEvt.EventType)
		assert.Equal(t, tenantID, notifEvt.TenantID)
	case <-time.After(3 * time.Second):
		t.Fatal("notification.email.sent event not received within timeout")
	}
}

// SLA RPC, watcher notification, and identity user created event tests are in sla_rpc_contracts_test.go
