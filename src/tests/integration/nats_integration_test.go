//go:build integration

// Package integration provides NATS infrastructure integration tests.
// Tests verify JetStream stream creation, request-reply, queue groups,
// MsgPack payload round-trip, and tenant subject filtering.
// [traces-to: ALL]
package integration

import (
	"context"
	"strings"
	"sync"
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

func TestNATS_EnsureStream_CreatesOnFirstCall(t *testing.T) {
	en, nc := containers.SetupEmbeddedNATS(t)
	_ = en
	client := containers.NewPkgNATSClient(t, en.URL)

	cfg := natspkg.DefaultStreamConfig("identity-service")
	err := client.EnsureStream(cfg)
	require.NoError(t, err)

	// Verify stream exists
	js, err := nc.JetStream()
	require.NoError(t, err)
	info, err := js.StreamInfo(cfg.Name)
	require.NoError(t, err)
	assert.Equal(t, cfg.Name, info.Config.Name)
	assert.Equal(t, gonats.WorkQueuePolicy, info.Config.Retention)
}

func TestNATS_EnsureStream_IdempotentSecondCall(t *testing.T) {
	en, _ := containers.SetupEmbeddedNATS(t)
	client := containers.NewPkgNATSClient(t, en.URL)

	cfg := natspkg.DefaultStreamConfig("incident-service")

	err := client.EnsureStream(cfg)
	require.NoError(t, err)

	// Second call should succeed (idempotent)
	err = client.EnsureStream(cfg)
	require.NoError(t, err)
}

func TestNATS_DefaultStreamConfig_SubjectPattern(t *testing.T) {
	tests := []struct {
		service        string
		expectedStream string
		expectedSubj   string
	}{
		{"identity-service", "IDENTITY_SERVICE", "tenant.*.identity-service.*.event.>"},
		{"incident-service", "INCIDENT_SERVICE", "tenant.*.incident-service.*.event.>"},
		{"sla-service", "SLA_SERVICE", "tenant.*.sla-service.*.event.>"},
		{"notification-service", "NOTIFICATION_SERVICE", "tenant.*.notification-service.*.event.>"},
	}

	for _, tc := range tests {
		t.Run(tc.service, func(t *testing.T) {
			cfg := natspkg.DefaultStreamConfig(tc.service)
			assert.Equal(t, tc.expectedStream, cfg.Name)
			require.Equal(t, 1, len(cfg.Subjects))
			assert.Equal(t, tc.expectedSubj, cfg.Subjects[0])
			assert.Equal(t, gonats.WorkQueuePolicy, cfg.Retention)
		})
	}
}

func TestNATS_RequestReply_RoundTrip(t *testing.T) {
	en, nc := containers.SetupEmbeddedNATS(t)

	// Register a handler using QueueSubscribe
	type echoReq struct {
		Message string `msgpack:"message"`
	}
	type echoResp struct {
		Echo string `msgpack:"echo"`
	}

	sub, err := nc.QueueSubscribe("tenant.*.test.echo.request.ping", "test-echo", func(msg *gonats.Msg) {
		var req echoReq
		if err := msgpack.Unmarshal(msg.Data, &req); err != nil {
			_ = msg.Respond([]byte("error"))
			return
		}
		resp := echoResp{Echo: "pong:" + req.Message}
		data, _ := msgpack.Marshal(resp)
		_ = msg.Respond(data)
	})
	require.NoError(t, err)
	t.Cleanup(func() { _ = sub.Unsubscribe() })

	// Send request via pkg/nats Client
	client := containers.NewPkgNATSClient(t, en.URL)
	ctx := tenant.WithTenant(context.Background(), &tenant.TenantContext{
		TenantID: "tenant-123",
		ActorID:  "actor-1",
	})

	reqPayload := echoReq{Message: "hello"}
	data, err := msgpack.Marshal(reqPayload)
	require.NoError(t, err)

	reply, err := client.Request(ctx, "tenant.tenant-123.test.echo.request.ping", data, 3*time.Second)
	require.NoError(t, err)

	var resp echoResp
	err = msgpack.Unmarshal(reply.Data, &resp)
	require.NoError(t, err)
	assert.Equal(t, "pong:hello", resp.Echo)
}

func TestNATS_RequestReply_TimeoutHandling(t *testing.T) {
	en, _ := containers.SetupEmbeddedNATS(t)
	client := containers.NewPkgNATSClient(t, en.URL)

	ctx := tenant.WithTenant(context.Background(), &tenant.TenantContext{
		TenantID: "tenant-123",
	})

	// No handler registered -- should timeout
	_, err := client.Request(ctx, "tenant.tenant-123.test.missing.request.ping", []byte("{}"), 200*time.Millisecond)
	assert.Error(t, err, "Request to unsubscribed subject should timeout")
}

func TestNATS_QueueGroupLoadBalancing_DistributesMessages(t *testing.T) {
	_, nc := containers.SetupEmbeddedNATS(t)

	var counter1, counter2 atomic.Int32
	subject := "tenant.*.test.lb.request.action"
	queue := "test-lb-group"

	// Two subscribers in the same queue group
	sub1, err := nc.QueueSubscribe(subject, queue, func(msg *gonats.Msg) {
		counter1.Add(1)
		_ = msg.Respond([]byte("1"))
	})
	require.NoError(t, err)
	t.Cleanup(func() { _ = sub1.Unsubscribe() })

	sub2, err := nc.QueueSubscribe(subject, queue, func(msg *gonats.Msg) {
		counter2.Add(1)
		_ = msg.Respond([]byte("2"))
	})
	require.NoError(t, err)
	t.Cleanup(func() { _ = sub2.Unsubscribe() })

	// Send multiple requests
	const numRequests = 20
	for i := 0; i < numRequests; i++ {
		msg := &gonats.Msg{
			Subject: "tenant.test-tenant.test.lb.request.action",
			Data:    []byte("req"),
			Header:  gonats.Header{},
		}
		msg.Header.Set(tenant.HeaderTenantID, "test-tenant")
		_, err := nc.RequestMsg(msg, 2*time.Second)
		require.NoError(t, err)
	}

	total := counter1.Load() + counter2.Load()
	assert.Equal(t, int32(numRequests), total, "All messages should be handled")
	// Both subscribers should get some messages (probabilistic but with 20 msgs very likely)
	assert.Greater(t, counter1.Load(), int32(0), "Subscriber 1 should receive at least 1 message")
	assert.Greater(t, counter2.Load(), int32(0), "Subscriber 2 should receive at least 1 message")
}

func TestNATS_JetStream_PublishSubscribe_EventFlow(t *testing.T) {
	en, nc := containers.SetupEmbeddedNATSWithStreams(t, "incident-service")

	js, err := nc.JetStream()
	require.NoError(t, err)

	type incidentEvent struct {
		IncidentID string `msgpack:"incident_id"`
		Action     string `msgpack:"action"`
	}

	received := make(chan *incidentEvent, 1)
	sub, err := js.QueueSubscribe(
		"tenant.*.incident-service.*.event.>",
		"test-event-handler",
		func(msg *gonats.Msg) {
			_ = msg.Ack()
			var evt natspkg.NATSEvent
			if err := msgpack.Unmarshal(msg.Data, &evt); err != nil {
				return
			}
			// Payload is the inner event
			payloadBytes, ok := evt.Payload.([]byte)
			if !ok {
				return
			}
			var ie incidentEvent
			if err := msgpack.Unmarshal(payloadBytes, &ie); err != nil {
				return
			}
			received <- &ie
		},
	)
	require.NoError(t, err)
	t.Cleanup(func() { _ = sub.Unsubscribe() })

	// Publish event via pkg/nats Client
	client := containers.NewPkgNATSClient(t, en.URL)
	ctx := tenant.WithTenant(context.Background(), &tenant.TenantContext{
		TenantID: "tenant-123",
	})

	innerPayload := incidentEvent{IncidentID: "inc-001", Action: "created"}
	innerData, err := msgpack.Marshal(innerPayload)
	require.NoError(t, err)

	event := &natspkg.NATSEvent{
		EventID:   "evt-001",
		EventType: "incident.incident.created",
		TenantID:  "tenant-123",
		ActorID:   "actor-1",
		Timestamp: time.Now().UTC().Format(time.RFC3339Nano),
		Payload:   innerData,
	}
	subject := natspkg.BuildEventSubject("tenant-123", "incident-service", "incident", "created")
	_, err = client.PublishEvent(ctx, subject, event)
	require.NoError(t, err)

	select {
	case evt := <-received:
		assert.Equal(t, "inc-001", evt.IncidentID)
		assert.Equal(t, "created", evt.Action)
	case <-time.After(5 * time.Second):
		t.Fatal("Timed out waiting for JetStream event")
	}
}

func TestNATS_TenantSubjectFiltering_OnlyReceivesOwnEvents(t *testing.T) {
	_, nc := containers.SetupEmbeddedNATSWithStreams(t, "identity-service")

	js, err := nc.JetStream()
	require.NoError(t, err)

	var tenantACount, tenantBCount atomic.Int32

	// Subscribe only to Tenant A events
	subA, err := js.QueueSubscribe(
		"tenant.tenant-aaa.identity-service.*.event.>",
		"test-filter-a",
		func(msg *gonats.Msg) {
			_ = msg.Ack()
			tenantACount.Add(1)
		},
	)
	require.NoError(t, err)
	t.Cleanup(func() { _ = subA.Unsubscribe() })

	// Subscribe only to Tenant B events
	subB, err := js.QueueSubscribe(
		"tenant.tenant-bbb.identity-service.*.event.>",
		"test-filter-b",
		func(msg *gonats.Msg) {
			_ = msg.Ack()
			tenantBCount.Add(1)
		},
	)
	require.NoError(t, err)
	t.Cleanup(func() { _ = subB.Unsubscribe() })

	// Publish events for both tenants
	eventA := &gonats.Msg{
		Subject: "tenant.tenant-aaa.identity-service.user.event.created",
		Data:    []byte("event-a"),
		Header:  gonats.Header{},
	}
	eventA.Header.Set(tenant.HeaderTenantID, "tenant-aaa")
	_, err = js.PublishMsg(eventA)
	require.NoError(t, err)

	eventB := &gonats.Msg{
		Subject: "tenant.tenant-bbb.identity-service.user.event.created",
		Data:    []byte("event-b"),
		Header:  gonats.Header{},
	}
	eventB.Header.Set(tenant.HeaderTenantID, "tenant-bbb")
	_, err = js.PublishMsg(eventB)
	require.NoError(t, err)

	// Wait for processing
	time.Sleep(500 * time.Millisecond)

	assert.Equal(t, int32(1), tenantACount.Load(), "Tenant A subscriber should see exactly 1 event")
	assert.Equal(t, int32(1), tenantBCount.Load(), "Tenant B subscriber should see exactly 1 event")
}

func TestNATS_MsgPackSerialization_RoundTrip(t *testing.T) {
	type complexPayload struct {
		ID        string                 `msgpack:"id"`
		Name      string                 `msgpack:"name"`
		Tags      []string               `msgpack:"tags"`
		Metadata  map[string]interface{} `msgpack:"metadata"`
		CreatedAt string                 `msgpack:"created_at"`
	}

	original := complexPayload{
		ID:   "test-001",
		Name: "Integration Test",
		Tags: []string{"nats", "msgpack", "test"},
		Metadata: map[string]interface{}{
			"priority": int64(5),
			"active":   true,
		},
		CreatedAt: "2026-03-29T12:00:00Z",
	}

	data, err := msgpack.Marshal(original)
	require.NoError(t, err)

	var decoded complexPayload
	err = msgpack.Unmarshal(data, &decoded)
	require.NoError(t, err)

	assert.Equal(t, original.ID, decoded.ID)
	assert.Equal(t, original.Name, decoded.Name)
	assert.Equal(t, original.Tags, decoded.Tags)
	assert.Equal(t, original.CreatedAt, decoded.CreatedAt)
}

func TestNATS_MsgPackSerialization_MissingFields(t *testing.T) {
	// Serialize a struct with only some fields set
	type partial struct {
		ID string `msgpack:"id"`
	}
	type full struct {
		ID     string `msgpack:"id"`
		Name   string `msgpack:"name"`
		Status string `msgpack:"status"`
	}

	p := partial{ID: "partial-001"}
	data, err := msgpack.Marshal(p)
	require.NoError(t, err)

	// Deserialize into full struct -- missing fields should be zero-valued
	var f full
	err = msgpack.Unmarshal(data, &f)
	require.NoError(t, err)
	assert.Equal(t, "partial-001", f.ID)
	assert.Equal(t, "", f.Name, "Missing field should be zero value")
	assert.Equal(t, "", f.Status, "Missing field should be zero value")
}

func TestNATS_MsgPackSerialization_ExtraFields(t *testing.T) {
	// Serialize a struct with extra fields
	type extended struct {
		ID    string `msgpack:"id"`
		Name  string `msgpack:"name"`
		Extra string `msgpack:"extra"`
	}
	type base struct {
		ID   string `msgpack:"id"`
		Name string `msgpack:"name"`
	}

	e := extended{ID: "ext-001", Name: "Extended", Extra: "ignored"}
	data, err := msgpack.Marshal(e)
	require.NoError(t, err)

	// Deserialize into base struct -- extra field should be ignored
	var b base
	err = msgpack.Unmarshal(data, &b)
	require.NoError(t, err)
	assert.Equal(t, "ext-001", b.ID)
	assert.Equal(t, "Extended", b.Name)
}

func TestNATS_SubjectBuilders_CorrectFormat(t *testing.T) {
	tests := []struct {
		name     string
		fn       func() string
		expected string
	}{
		{
			"EventSubject",
			func() string { return natspkg.BuildEventSubject("t-123", "incident-service", "incident", "created") },
			"tenant.t-123.incident-service.incident.event.created",
		},
		{
			"RequestSubject",
			func() string { return natspkg.BuildRequestSubject("t-123", "identity-service", "user", "create") },
			"tenant.t-123.identity-service.user.request.create",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			result := tc.fn()
			assert.Equal(t, tc.expected, result)
			parts := strings.Split(result, ".")
			assert.Equal(t, "tenant", parts[0])
			assert.Equal(t, "t-123", parts[1])
		})
	}
}

func TestNATS_RespondSuccess_MsgPackEncoded(t *testing.T) {
	_, nc := containers.SetupEmbeddedNATS(t)

	type resp struct {
		Status string `msgpack:"status"`
	}

	sub, err := nc.Subscribe("test.respond.success", func(msg *gonats.Msg) {
		natspkg.RespondSuccess(msg, resp{Status: "ok"})
	})
	require.NoError(t, err)
	t.Cleanup(func() { _ = sub.Unsubscribe() })

	reply, err := nc.Request("test.respond.success", []byte(""), 2*time.Second)
	require.NoError(t, err)

	var r resp
	err = msgpack.Unmarshal(reply.Data, &r)
	require.NoError(t, err)
	assert.Equal(t, "ok", r.Status)
}

func TestNATS_RespondError_HasErrorHeader(t *testing.T) {
	_, nc := containers.SetupEmbeddedNATS(t)

	sub, err := nc.Subscribe("test.respond.error", func(msg *gonats.Msg) {
		natspkg.RespondError(msg, &natspkg.NATSError{
			Code:    "NOT_FOUND",
			Message: "entity not found",
		})
	})
	require.NoError(t, err)
	t.Cleanup(func() { _ = sub.Unsubscribe() })

	reply, err := nc.Request("test.respond.error", []byte(""), 2*time.Second)
	require.NoError(t, err)
	assert.Equal(t, "error", reply.Header.Get("Nats-Status"))

	var natsErr natspkg.NATSError
	err = msgpack.Unmarshal(reply.Data, &natsErr)
	require.NoError(t, err)
	assert.Equal(t, "NOT_FOUND", natsErr.Code)
}

func TestNATS_TenantContextPropagation_ViaHeaders(t *testing.T) {
	_, nc := containers.SetupEmbeddedNATS(t)

	var receivedTC *tenant.TenantContext
	var mu sync.Mutex

	sub, err := nc.QueueSubscribe("tenant.*.test.ctx.request.check", "test-ctx", func(msg *gonats.Msg) {
		tc, err := tenant.FromNATSMsg(msg)
		if err == nil {
			mu.Lock()
			receivedTC = tc
			mu.Unlock()
		}
		_ = msg.Respond([]byte("ok"))
	})
	require.NoError(t, err)
	t.Cleanup(func() { _ = sub.Unsubscribe() })

	msg := &gonats.Msg{
		Subject: "tenant.t-prop.test.ctx.request.check",
		Data:    []byte(""),
		Header:  gonats.Header{},
	}
	msg.Header.Set(tenant.HeaderTenantID, "t-prop")
	msg.Header.Set(tenant.HeaderActorID, "actor-42")
	msg.Header.Set(tenant.HeaderRequestID, "req-999")

	_, err = nc.RequestMsg(msg, 2*time.Second)
	require.NoError(t, err)

	mu.Lock()
	defer mu.Unlock()
	require.NotNil(t, receivedTC)
	assert.Equal(t, "t-prop", receivedTC.TenantID)
	assert.Equal(t, "actor-42", receivedTC.ActorID)
	assert.Equal(t, "req-999", receivedTC.RequestID)
}
