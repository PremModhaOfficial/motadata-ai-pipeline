//go:build integration

// Package integration provides cross-service integration tests.
// Tests verify event-driven flows across service boundaries via embedded NATS.
// All inter-service communication uses NATS -- no HTTP between services.
// [traces-to: ALL]
package integration

import (
	"sync/atomic"
	"testing"
	"time"

	gonats "github.com/nats-io/nats.go"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/vmihailenco/msgpack/v5"

	natspkg "github.com/motadata/platform/pkg/nats"
	"github.com/motadata/platform/pkg/tenant"
	"github.com/motadata/platform/tests/containers"
)

// TestCrossService_IncidentCreated_TriggersAutoSLATimerStart verifies:
// 1. Incident service publishes incident.created event to JetStream
// 2. SLA service subscribes and receives the event
// 3. SLA service auto-starts a timer (mocked as acknowledgment here)
func TestCrossService_IncidentCreated_TriggersAutoSLATimerStart(t *testing.T) {
	_, nc := containers.SetupEmbeddedNATSWithStreams(t, "incident-service")

	js, err := nc.JetStream()
	require.NoError(t, err)

	type incidentCreatedEvent struct {
		IncidentID string `msgpack:"incident_id"`
		TenantID   string `msgpack:"tenant_id"`
		Priority   string `msgpack:"priority"`
		Status     string `msgpack:"status"`
	}

	// SLA service subscriber -- would normally start a timer
	slaReceived := make(chan *incidentCreatedEvent, 1)
	sub, err := js.QueueSubscribe(
		"tenant.*.incident-service.incident.event.created",
		"sla-timer-start",
		func(msg *gonats.Msg) {
			_ = msg.Ack()
			var evt natspkg.NATSEvent
			if err := msgpack.Unmarshal(msg.Data, &evt); err != nil {
				return
			}
			payloadBytes, ok := evt.Payload.([]byte)
			if !ok {
				return
			}
			var ice incidentCreatedEvent
			if err := msgpack.Unmarshal(payloadBytes, &ice); err != nil {
				return
			}
			slaReceived <- &ice
		},
	)
	require.NoError(t, err)
	t.Cleanup(func() { _ = sub.Unsubscribe() })

	// Simulate incident service publishing a created event
	innerPayload := incidentCreatedEvent{
		IncidentID: "inc-cross-001",
		TenantID:   "tenant-x",
		Priority:   "P1",
		Status:     "open",
	}
	innerData, err := msgpack.Marshal(innerPayload)
	require.NoError(t, err)

	event := &natspkg.NATSEvent{
		EventID:   "evt-cross-001",
		EventType: "incident.incident.created",
		TenantID:  "tenant-x",
		ActorID:   "actor-1",
		Timestamp: time.Now().UTC().Format(time.RFC3339Nano),
		Payload:   innerData,
	}
	eventData, err := msgpack.Marshal(event)
	require.NoError(t, err)

	msg := &gonats.Msg{
		Subject: "tenant.tenant-x.incident-service.incident.event.created",
		Data:    eventData,
		Header:  gonats.Header{},
	}
	msg.Header.Set(tenant.HeaderTenantID, "tenant-x")
	_, err = js.PublishMsg(msg)
	require.NoError(t, err)

	select {
	case evt := <-slaReceived:
		assert.Equal(t, "inc-cross-001", evt.IncidentID)
		assert.Equal(t, "P1", evt.Priority)
	case <-time.After(5 * time.Second):
		t.Fatal("SLA service did not receive incident.created event")
	}
}

// TestCrossService_SLABreach_TriggersNotificationEvent verifies:
// SLA breach -> notification service receives the breach event.
func TestCrossService_SLABreach_TriggersNotificationEvent(t *testing.T) {
	_, nc := containers.SetupEmbeddedNATSWithStreams(t, "sla-service")

	js, err := nc.JetStream()
	require.NoError(t, err)

	type slaBreachEvent struct {
		TimerID    string `msgpack:"timer_id"`
		IncidentID string `msgpack:"incident_id"`
		Metric     string `msgpack:"metric"`
	}

	// Notification service subscriber
	notifReceived := make(chan *slaBreachEvent, 1)
	sub, err := js.QueueSubscribe(
		"tenant.*.sla-service.timer.event.breached",
		"notification-breach-handler",
		func(msg *gonats.Msg) {
			_ = msg.Ack()
			var evt natspkg.NATSEvent
			if err := msgpack.Unmarshal(msg.Data, &evt); err != nil {
				return
			}
			payloadBytes, ok := evt.Payload.([]byte)
			if !ok {
				return
			}
			var sbe slaBreachEvent
			if err := msgpack.Unmarshal(payloadBytes, &sbe); err != nil {
				return
			}
			notifReceived <- &sbe
		},
	)
	require.NoError(t, err)
	t.Cleanup(func() { _ = sub.Unsubscribe() })

	// Simulate SLA service publishing a breach event
	inner := slaBreachEvent{
		TimerID:    "timer-001",
		IncidentID: "inc-breach-001",
		Metric:     "response",
	}
	innerData, _ := msgpack.Marshal(inner)

	event := &natspkg.NATSEvent{
		EventID:   "evt-breach-001",
		EventType: "sla.timer.breached",
		TenantID:  "tenant-y",
		Timestamp: time.Now().UTC().Format(time.RFC3339Nano),
		Payload:   innerData,
	}
	eventData, _ := msgpack.Marshal(event)

	breachMsg := &gonats.Msg{
		Subject: "tenant.tenant-y.sla-service.timer.event.breached",
		Data:    eventData,
		Header:  gonats.Header{},
	}
	breachMsg.Header.Set(tenant.HeaderTenantID, "tenant-y")
	_, err = js.PublishMsg(breachMsg)
	require.NoError(t, err)

	select {
	case evt := <-notifReceived:
		assert.Equal(t, "timer-001", evt.TimerID)
		assert.Equal(t, "inc-breach-001", evt.IncidentID)
		assert.Equal(t, "response", evt.Metric)
	case <-time.After(5 * time.Second):
		t.Fatal("Notification service did not receive SLA breach event")
	}
}

// TestCrossService_UserDeactivation_PropagatesSessionInvalidation verifies:
// Identity service deactivates user -> publishes user.deactivated event
// -> session invalidation handler receives and can clear sessions.
func TestCrossService_UserDeactivation_PropagatesSessionInvalidation(t *testing.T) {
	_, nc := containers.SetupEmbeddedNATSWithStreams(t, "identity-service")

	js, err := nc.JetStream()
	require.NoError(t, err)

	type userDeactivatedEvent struct {
		UserID   string `msgpack:"user_id"`
		TenantID string `msgpack:"tenant_id"`
	}

	sessionInvalidated := make(chan *userDeactivatedEvent, 1)
	sub, err := js.QueueSubscribe(
		"tenant.*.identity-service.user.event.deactivated",
		"session-invalidator",
		func(msg *gonats.Msg) {
			_ = msg.Ack()
			var evt natspkg.NATSEvent
			if err := msgpack.Unmarshal(msg.Data, &evt); err != nil {
				return
			}
			payloadBytes, ok := evt.Payload.([]byte)
			if !ok {
				return
			}
			var ude userDeactivatedEvent
			if err := msgpack.Unmarshal(payloadBytes, &ude); err != nil {
				return
			}
			sessionInvalidated <- &ude
		},
	)
	require.NoError(t, err)
	t.Cleanup(func() { _ = sub.Unsubscribe() })

	// Simulate identity service publishing user.deactivated event
	inner := userDeactivatedEvent{UserID: "user-deact-001", TenantID: "tenant-z"}
	innerData, _ := msgpack.Marshal(inner)

	event := &natspkg.NATSEvent{
		EventID:   "evt-deact-001",
		EventType: "identity.user.deactivated",
		TenantID:  "tenant-z",
		Timestamp: time.Now().UTC().Format(time.RFC3339Nano),
		Payload:   innerData,
	}
	eventData, _ := msgpack.Marshal(event)

	deactMsg := &gonats.Msg{
		Subject: "tenant.tenant-z.identity-service.user.event.deactivated",
		Data:    eventData,
		Header:  gonats.Header{},
	}
	deactMsg.Header.Set(tenant.HeaderTenantID, "tenant-z")
	_, err = js.PublishMsg(deactMsg)
	require.NoError(t, err)

	select {
	case evt := <-sessionInvalidated:
		assert.Equal(t, "user-deact-001", evt.UserID)
		assert.Equal(t, "tenant-z", evt.TenantID)
	case <-time.After(5 * time.Second):
		t.Fatal("Session invalidation handler did not receive user.deactivated event")
	}
}

// TestCrossService_TenantIsolation_EventsNotLeakedAcrossTenants verifies
// events published for tenant A are never received by tenant B subscriber.
func TestCrossService_TenantIsolation_EventsNotLeakedAcrossTenants(t *testing.T) {
	_, nc := containers.SetupEmbeddedNATSWithStreams(t, "incident-service")

	js, err := nc.JetStream()
	require.NoError(t, err)

	var tenantAReceived, tenantBReceived atomic.Int32

	// Subscriber for Tenant A only
	subA, err := js.QueueSubscribe(
		"tenant.tenant-alpha.incident-service.*.event.>",
		"cross-iso-a",
		func(msg *gonats.Msg) {
			_ = msg.Ack()
			tenantAReceived.Add(1)
		},
	)
	require.NoError(t, err)
	t.Cleanup(func() { _ = subA.Unsubscribe() })

	// Subscriber for Tenant B only
	subB, err := js.QueueSubscribe(
		"tenant.tenant-beta.incident-service.*.event.>",
		"cross-iso-b",
		func(msg *gonats.Msg) {
			_ = msg.Ack()
			tenantBReceived.Add(1)
		},
	)
	require.NoError(t, err)
	t.Cleanup(func() { _ = subB.Unsubscribe() })

	// Publish events for Tenant A only
	for i := 0; i < 5; i++ {
		evtMsg := &gonats.Msg{
			Subject: "tenant.tenant-alpha.incident-service.incident.event.updated",
			Data:    []byte("alpha-event"),
			Header:  gonats.Header{},
		}
		evtMsg.Header.Set(tenant.HeaderTenantID, "tenant-alpha")
		_, err := js.PublishMsg(evtMsg)
		require.NoError(t, err)
	}

	time.Sleep(500 * time.Millisecond)

	assert.Equal(t, int32(5), tenantAReceived.Load(), "Tenant A should receive all 5 events")
	assert.Equal(t, int32(0), tenantBReceived.Load(), "Tenant B should receive 0 events")
}

// TestCrossService_CacheInvalidation_PropagatesToAllServices verifies
// DAL cache invalidation events reach all subscribed entity services.
func TestCrossService_CacheInvalidation_PropagatesToAllServices(t *testing.T) {
	_, nc := containers.SetupEmbeddedNATSWithStreams(t, "data-access-layer")

	js, err := nc.JetStream()
	require.NoError(t, err)

	var svc1Count, svc2Count atomic.Int32

	// Two different services subscribe to cache invalidation
	sub1, err := js.QueueSubscribe(
		"tenant.*.data-access-layer.cache.event.>",
		"identity-l1-clear",
		func(msg *gonats.Msg) {
			_ = msg.Ack()
			svc1Count.Add(1)
		},
	)
	require.NoError(t, err)
	t.Cleanup(func() { _ = sub1.Unsubscribe() })

	sub2, err := js.QueueSubscribe(
		"tenant.*.data-access-layer.cache.event.>",
		"incident-l1-clear",
		func(msg *gonats.Msg) {
			_ = msg.Ack()
			svc2Count.Add(1)
		},
	)
	require.NoError(t, err)
	t.Cleanup(func() { _ = sub2.Unsubscribe() })

	// Publish invalidation event
	evtMsg := &gonats.Msg{
		Subject: "tenant.test-tenant.data-access-layer.cache.event.invalidated",
		Data:    []byte("invalidation-payload"),
		Header:  gonats.Header{},
	}
	evtMsg.Header.Set(tenant.HeaderTenantID, "test-tenant")
	_, err = js.PublishMsg(evtMsg)
	require.NoError(t, err)

	time.Sleep(500 * time.Millisecond)

	// With WorkQueue retention and different queue groups, each group gets the message
	assert.Equal(t, int32(1), svc1Count.Load(), "Service 1 should receive invalidation")
	assert.Equal(t, int32(1), svc2Count.Load(), "Service 2 should receive invalidation")
}
