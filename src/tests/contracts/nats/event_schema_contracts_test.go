//go:build contract

// Package nats_contracts tests NATS JetStream event schema contracts.
// Verifies MsgPack event payloads, subject naming, and backward compatibility.
// ALL events use JetStream js.PublishMsg() — core NATS nc.Publish() is FORBIDDEN.
// [traces-to: ALL]
package nats_contracts_test

import (
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	gonats "github.com/nats-io/nats.go"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/vmihailenco/msgpack/v5"

	"github.com/motadata/platform/tests/contracts/helpers"
)

// eventContractCase defines an event contract test case.
type eventContractCase struct {
	name      string
	tenantID  string
	service   string
	entity    string
	action    string
	eventType string
	payload   interface{}
}

// ─────────────────────────────────────────────────────────────────────────────
// Subject naming convention tests
// ─────────────────────────────────────────────────────────────────────────────

func TestSubjectNaming_Format_MatchesConvention(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name     string
		tenantID string
		service  string
		entity   string
		action   string
		wantSubj string
	}{
		{
			name: "incident_created",
			tenantID: "abc12345", service: "incident", entity: "incident", action: "created",
			wantSubj: "tenant.abc12345.incident.incident.event.created",
		},
		{
			name: "identity_user_created",
			tenantID: "def67890", service: "identity", entity: "user", action: "created",
			wantSubj: "tenant.def67890.identity.user.event.created",
		},
		{
			name: "sla_breached",
			tenantID: "aaa11111", service: "sla", entity: "timer", action: "breached",
			wantSubj: "tenant.aaa11111.sla.timer.event.breached",
		},
		{
			name: "dal_cache_invalidated",
			tenantID: "bbb22222", service: "dal", entity: "cache", action: "invalidated",
			wantSubj: "tenant.bbb22222.dal.cache.event.invalidated",
		},
		{
			name: "notification_sent",
			tenantID: "ccc33333", service: "notification", entity: "email", action: "sent",
			wantSubj: "tenant.ccc33333.notification.email.event.sent",
		},
	}

	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			got := helpers.BuildEventSubject(tc.tenantID, tc.service, tc.entity, tc.action)
			assert.Equal(t, tc.wantSubj, got)
			assert.True(t, strings.HasPrefix(got, "tenant."), "subject must start with 'tenant.'")
			assert.Contains(t, got, ".event.", "event subjects must contain '.event.'")
		})
	}
}

func TestSubjectNaming_RequestFormat_ContainsRequestSegment(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name     string
		tenantID string
		service  string
		entity   string
		action   string
		wantSubj string
	}{
		{
			name: "dal_query_execute",
			tenantID: "tid001", service: "dal", entity: "query", action: "execute",
			wantSubj: "tenant.tid001.dal.query.request.execute",
		},
		{
			name: "identity_user_create",
			tenantID: "tid002", service: "identity", entity: "user", action: "create",
			wantSubj: "tenant.tid002.identity.user.request.create",
		},
		{
			name: "incident_incident_create",
			tenantID: "tid003", service: "incident", entity: "incident", action: "create",
			wantSubj: "tenant.tid003.incident.incident.request.create",
		},
	}

	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			got := helpers.BuildSubject(tc.tenantID, tc.service, tc.entity, tc.action)
			assert.Equal(t, tc.wantSubj, got)
			assert.Contains(t, got, ".request.", "RPC subjects must contain '.request.'")
		})
	}
}

// ─────────────────────────────────────────────────────────────────────────────
// NATSEvent envelope serialization tests
// ─────────────────────────────────────────────────────────────────────────────

func TestNATSEvent_MsgPackRoundTrip_PreservesAllFields(t *testing.T) {
	t.Parallel()

	original := &helpers.NATSEvent{
		EventID:   uuid.New().String(),
		EventType: "incident.created",
		TenantID:  "abc12345",
		ActorID:   uuid.New().String(),
		Timestamp: time.Now().UTC().Format(time.RFC3339),
		Payload: map[string]interface{}{
			"incident_id": uuid.New().String(),
			"title":       "Disk full on prod-db-01",
			"priority":    "high",
		},
	}

	data := helpers.MarshalMsgPack(t, original)
	require.NotEmpty(t, data)

	var decoded helpers.NATSEvent
	helpers.UnmarshalMsgPack(t, data, &decoded)

	assert.Equal(t, original.EventID, decoded.EventID)
	assert.Equal(t, original.EventType, decoded.EventType)
	assert.Equal(t, original.TenantID, decoded.TenantID)
	assert.Equal(t, original.ActorID, decoded.ActorID)
	assert.Equal(t, original.Timestamp, decoded.Timestamp)
	assert.NotNil(t, decoded.Payload)
}

func TestNATSEvent_RequiredFields_ZeroValueWhenMissing(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name      string
		rawFields map[string]interface{}
		checkFn   func(t *testing.T, evt helpers.NATSEvent)
	}{
		{
			name: "empty_event_id_is_zero_value",
			rawFields: map[string]interface{}{
				"event_type": "incident.created",
				"tenant_id":  "abc12345",
			},
			checkFn: func(t *testing.T, evt helpers.NATSEvent) {
				assert.Empty(t, evt.EventID, "missing event_id should be empty string")
				assert.Equal(t, "incident.created", evt.EventType)
			},
		},
		{
			name: "all_required_fields_present",
			rawFields: map[string]interface{}{
				"event_id":   uuid.New().String(),
				"event_type": "user.created",
				"tenant_id":  "def67890",
				"actor_id":   uuid.New().String(),
				"timestamp":  time.Now().UTC().Format(time.RFC3339),
			},
			checkFn: func(t *testing.T, evt helpers.NATSEvent) {
				assert.NotEmpty(t, evt.EventID)
				assert.NotEmpty(t, evt.TenantID)
				assert.Equal(t, "user.created", evt.EventType)
			},
		},
	}

	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			data, err := msgpack.Marshal(tc.rawFields)
			require.NoError(t, err)

			var evt helpers.NATSEvent
			require.NoError(t, msgpack.Unmarshal(data, &evt))
			tc.checkFn(t, evt)
		})
	}
}

// ─────────────────────────────────────────────────────────────────────────────
// JetStream publish + subscribe round-trip contract
// ─────────────────────────────────────────────────────────────────────────────

func TestJetStreamEvent_PublishSubscribe_ContractRoundTrip(t *testing.T) {
	t.Parallel()

	url := helpers.StartEmbeddedNATS(t)
	nc := helpers.ConnectNATS(t, url)
	js := helpers.ConnectJetStream(t, nc)

	tenantID := "abc12345"
	streamName := "INCIDENT"
	subjectFilter := "tenant.*.incident.*.event.>"

	helpers.EnsureStream(t, js, &gonats.StreamConfig{
		Name:      streamName,
		Subjects:  []string{subjectFilter},
		Retention: gonats.WorkQueuePolicy,
		MaxAge:    1 * time.Hour,
	})

	cases := []eventContractCase{
		{
			name: "incident_created_event",
			tenantID: tenantID, service: "incident", entity: "incident", action: "created",
			eventType: "incident.created",
			payload: map[string]interface{}{
				"incident_id": uuid.New().String(),
				"title":       "Service degradation",
				"priority":    "critical",
				"status":      "open",
			},
		},
		{
			name: "incident_status_changed_event",
			tenantID: tenantID, service: "incident", entity: "incident", action: "status_changed",
			eventType: "incident.status_changed",
			payload: map[string]interface{}{
				"incident_id": uuid.New().String(),
				"old_status":  "open",
				"new_status":  "in_progress",
				"changed_by":  uuid.New().String(),
			},
		},
		{
			name: "incident_assigned_event",
			tenantID: tenantID, service: "incident", entity: "incident", action: "assigned",
			eventType: "incident.assigned",
			payload: map[string]interface{}{
				"incident_id": uuid.New().String(),
				"assignee_id": uuid.New().String(),
			},
		},
		{
			name: "incident_resolved_event",
			tenantID: tenantID, service: "incident", entity: "incident", action: "resolved",
			eventType: "incident.resolved",
			payload: map[string]interface{}{
				"incident_id":     uuid.New().String(),
				"resolved_by":     uuid.New().String(),
				"resolution_note": "Root cause identified and fixed",
			},
		},
	}

	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			subject := helpers.BuildEventSubject(tc.tenantID, tc.service, tc.entity, tc.action)
			event := &helpers.NATSEvent{
				EventID:   uuid.New().String(),
				EventType: tc.eventType,
				TenantID:  tc.tenantID,
				ActorID:   uuid.New().String(),
				Timestamp: time.Now().UTC().Format(time.RFC3339),
				Payload:   tc.payload,
			}

			data := helpers.MarshalMsgPack(t, event)
			ack := helpers.PublishJetStream(t, js, subject, data)
			require.NotNil(t, ack, "JetStream must return ack for durable events")
			assert.Equal(t, streamName, ack.Stream)

			sub, err := js.SubscribeSync(subject, gonats.DeliverAll())
			require.NoError(t, err)
			t.Cleanup(func() { sub.Unsubscribe() }) //nolint:errcheck

			msg, err := sub.NextMsg(2 * time.Second)
			require.NoError(t, err)

			var decoded helpers.NATSEvent
			helpers.UnmarshalMsgPack(t, msg.Data, &decoded)

			assert.Equal(t, event.EventID, decoded.EventID)
			assert.Equal(t, event.EventType, decoded.EventType)
			assert.Equal(t, event.TenantID, decoded.TenantID)
			assert.NotEmpty(t, decoded.Timestamp)
			assert.NotNil(t, decoded.Payload)

			_ = msg.Ack()
		})
	}
}
