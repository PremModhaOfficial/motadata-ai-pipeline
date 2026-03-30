//go:build contract

// Package nats_contracts — JetStream stream ownership and schema evolution tests.
// Verifies per-service stream isolation, tenant isolation, and backward compatibility.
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
// Schema backward compatibility contract
// ─────────────────────────────────────────────────────────────────────────────

func TestEventSchema_BackwardCompatibility_NewOptionalFieldsDoNotBreakConsumer(t *testing.T) {
	t.Parallel()

	type OldIncidentPayload struct {
		IncidentID string `msgpack:"incident_id"`
		Title      string `msgpack:"title"`
	}

	type NewIncidentPayload struct {
		IncidentID  string   `msgpack:"incident_id"`
		Title       string   `msgpack:"title"`
		Priority    string   `msgpack:"priority"`    // new optional field
		Tags        []string `msgpack:"tags"`         // new optional field
		ExternalRef string   `msgpack:"external_ref"` // new optional field
	}

	newPayload := &NewIncidentPayload{
		IncidentID:  uuid.New().String(),
		Title:       "Backward compat test",
		Priority:    "high",
		Tags:        []string{"network", "prod"},
		ExternalRef: "INC-9999",
	}

	newEvent := map[string]interface{}{
		"event_id":   uuid.New().String(),
		"event_type": "incident.created",
		"tenant_id":  "abc12345",
		"actor_id":   uuid.New().String(),
		"timestamp":  time.Now().UTC().Format(time.RFC3339),
		"payload":    newPayload,
	}

	data, err := msgpack.Marshal(newEvent)
	require.NoError(t, err)

	// Old consumer struct — does NOT know about new fields
	var oldEvent struct {
		EventID   string              `msgpack:"event_id"`
		EventType string              `msgpack:"event_type"`
		TenantID  string              `msgpack:"tenant_id"`
		Timestamp string              `msgpack:"timestamp"`
		Payload   *OldIncidentPayload `msgpack:"payload"`
	}

	err = msgpack.Unmarshal(data, &oldEvent)
	require.NoError(t, err, "consumer with old schema must not fail on new fields")
	assert.Equal(t, "incident.created", oldEvent.EventType)
	assert.Equal(t, "abc12345", oldEvent.TenantID)
	if oldEvent.Payload != nil {
		assert.Equal(t, "Backward compat test", oldEvent.Payload.Title)
	}
}

func TestEventSchema_RemovedRequiredField_BreaksConsumerAsExpected(t *testing.T) {
	t.Parallel()

	// Documents the risk: removing a required field makes consumers receive zero values.
	type ConsumerExpects struct {
		EventID   string `msgpack:"event_id"`
		EventType string `msgpack:"event_type"`
		TenantID  string `msgpack:"tenant_id"`
		ActorID   string `msgpack:"actor_id"` // consumer requires this
	}

	brokenEvent := map[string]interface{}{
		"event_id":   uuid.New().String(),
		"event_type": "incident.created",
		"tenant_id":  "abc12345",
		// actor_id intentionally omitted — breaking change
	}

	data, err := msgpack.Marshal(brokenEvent)
	require.NoError(t, err)

	var consumer ConsumerExpects
	require.NoError(t, msgpack.Unmarshal(data, &consumer))

	// MsgPack gives zero value for missing fields — consumer must validate ActorID
	assert.Empty(t, consumer.ActorID, "missing required field produces zero value — consumer must validate")
	assert.NotEmpty(t, consumer.TenantID)
}

// ─────────────────────────────────────────────────────────────────────────────
// Per-service stream ownership contract
// ─────────────────────────────────────────────────────────────────────────────

func TestStreamOwnership_EachServiceOwnsItsStream(t *testing.T) {
	t.Parallel()

	url := helpers.StartEmbeddedNATS(t)
	nc := helpers.ConnectNATS(t, url)
	js := helpers.ConnectJetStream(t, nc)

	streamDefs := []struct {
		streamName    string
		subjectFilter string
		service       string
		entity        string
		tenantID      string
	}{
		{
			streamName: "INCIDENT", subjectFilter: "tenant.*.incident.*.event.>",
			service: "incident", entity: "incident", tenantID: "tid001",
		},
		{
			streamName: "IDENTITY", subjectFilter: "tenant.*.identity.*.event.>",
			service: "identity", entity: "user", tenantID: "tid001",
		},
		{
			streamName: "SLA", subjectFilter: "tenant.*.sla.*.event.>",
			service: "sla", entity: "timer", tenantID: "tid001",
		},
		{
			streamName: "NOTIFICATION", subjectFilter: "tenant.*.notification.*.event.>",
			service: "notification", entity: "email", tenantID: "tid001",
		},
		{
			streamName: "DAL", subjectFilter: "tenant.*.dal.*.event.>",
			service: "dal", entity: "cache", tenantID: "tid001",
		},
	}

	for _, def := range streamDefs {
		def := def
		t.Run(def.streamName, func(t *testing.T) {
			helpers.EnsureStream(t, js, &gonats.StreamConfig{
				Name:      def.streamName,
				Subjects:  []string{def.subjectFilter},
				Retention: gonats.WorkQueuePolicy,
				MaxAge:    1 * time.Hour,
			})

			subject := helpers.BuildEventSubject(def.tenantID, def.service, def.entity, "created")
			event := &helpers.NATSEvent{
				EventID:   uuid.New().String(),
				EventType: def.service + ".created",
				TenantID:  def.tenantID,
				ActorID:   uuid.New().String(),
				Timestamp: time.Now().UTC().Format(time.RFC3339),
				Payload:   map[string]interface{}{"test": true},
			}

			data := helpers.MarshalMsgPack(t, event)
			ack, err := js.Publish(subject, data)
			require.NoError(t, err, "stream %s must accept events on %s", def.streamName, subject)
			assert.Equal(t, def.streamName, ack.Stream)
		})
	}
}

// ─────────────────────────────────────────────────────────────────────────────
// Tenant isolation via subject-scoped subscriptions
// ─────────────────────────────────────────────────────────────────────────────

func TestStreamOwnership_TenantIsolation_SameEventDifferentTenants(t *testing.T) {
	t.Parallel()

	url := helpers.StartEmbeddedNATS(t)
	nc := helpers.ConnectNATS(t, url)
	js := helpers.ConnectJetStream(t, nc)

	helpers.EnsureStream(t, js, &gonats.StreamConfig{
		Name:      "INCIDENT_ISOLATION_TEST",
		Subjects:  []string{"tenant.*.incident.*.event.>"},
		Retention: gonats.LimitsPolicy,
		MaxAge:    1 * time.Hour,
	})

	tenant1 := "aaaa1111"
	tenant2 := "bbbb2222"

	publishEvent := func(tenantID, incidentID string) {
		subject := helpers.BuildEventSubject(tenantID, "incident", "incident", "created")
		event := &helpers.NATSEvent{
			EventID:   uuid.New().String(),
			EventType: "incident.created",
			TenantID:  tenantID,
			ActorID:   uuid.New().String(),
			Timestamp: time.Now().UTC().Format(time.RFC3339),
			Payload:   map[string]interface{}{"incident_id": incidentID},
		}
		data := helpers.MarshalMsgPack(t, event)
		_, err := js.Publish(subject, data)
		require.NoError(t, err)
	}

	publishEvent(tenant1, uuid.New().String())
	publishEvent(tenant2, uuid.New().String())

	sub1, err := js.SubscribeSync(
		helpers.BuildEventSubject(tenant1, "incident", "incident", "created"),
		gonats.DeliverAll(),
	)
	require.NoError(t, err)
	t.Cleanup(func() { sub1.Unsubscribe() }) //nolint:errcheck

	msg1, err := sub1.NextMsg(2 * time.Second)
	require.NoError(t, err)

	var evt1 helpers.NATSEvent
	helpers.UnmarshalMsgPack(t, msg1.Data, &evt1)
	assert.Equal(t, tenant1, evt1.TenantID, "tenant1 subscriber must only receive tenant1 events")

	sub2, err := js.SubscribeSync(
		helpers.BuildEventSubject(tenant2, "incident", "incident", "created"),
		gonats.DeliverAll(),
	)
	require.NoError(t, err)
	t.Cleanup(func() { sub2.Unsubscribe() }) //nolint:errcheck

	msg2, err := sub2.NextMsg(2 * time.Second)
	require.NoError(t, err)

	var evt2 helpers.NATSEvent
	helpers.UnmarshalMsgPack(t, msg2.Data, &evt2)
	assert.Equal(t, tenant2, evt2.TenantID, "tenant2 subscriber must only receive tenant2 events")
}
