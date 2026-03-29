//go:build testing

// Package testutil — embedded NATS server helpers for testing.
// All NATS payloads use MsgPack (vmihailenco/msgpack/v5) — NEVER encoding/json.
// Helpers create isolated embedded NATS servers per test and register cleanup.
// [traces-to: ALL]
package testutil

import (
	"context"
	"fmt"
	"testing"
	"time"

	gonats "github.com/nats-io/nats.go"
	natsserver "github.com/nats-io/nats-server/v2/server"
	"github.com/vmihailenco/msgpack/v5"

	natspkg  "github.com/motadata/platform/pkg/nats"
	"github.com/motadata/platform/pkg/tenant"
)

// ─────────────────────────────────────────────────────────────────────────────
// Embedded NATS server setup
// ─────────────────────────────────────────────────────────────────────────────

// NATSTestServer wraps an embedded NATS server with JetStream for tests.
type NATSTestServer struct {
	Server *natsserver.Server
	URL    string
}

// SetupEmbeddedNATS starts an in-process NATS server with JetStream and
// returns a connected *nats.Conn. Registers t.Cleanup() for shutdown.
// All tests get their own isolated server — no shared state.
func SetupEmbeddedNATS(t *testing.T) *gonats.Conn {
	t.Helper()

	opts := &natsserver.Options{
		Host:      "127.0.0.1",
		Port:      -1, // random available port
		JetStream: true,
		NoLog:     true,
		NoSigs:    true,
		Debug:     false,
		Trace:     false,
	}
	srv, err := natsserver.NewServer(opts)
	if err != nil {
		t.Fatalf("SetupEmbeddedNATS: failed to create server: %v", err)
	}
	srv.Start()
	if !srv.ReadyForConnections(5 * time.Second) {
		t.Fatal("SetupEmbeddedNATS: server did not become ready in time")
	}

	url := fmt.Sprintf("nats://%s", srv.Addr().String())
	nc, err := gonats.Connect(url, gonats.MaxReconnects(3))
	if err != nil {
		srv.Shutdown()
		t.Fatalf("SetupEmbeddedNATS: failed to connect: %v", err)
	}

	t.Cleanup(func() {
		if nc.IsConnected() {
			_ = nc.Drain()
		}
		srv.Shutdown()
		srv.WaitForShutdown()
	})

	return nc
}

// SetupEmbeddedNATSWithStreams starts an embedded NATS server and pre-creates
// JetStream WorkQueue streams for the given service names.
func SetupEmbeddedNATSWithStreams(t *testing.T, services ...string) *gonats.Conn {
	t.Helper()
	nc := SetupEmbeddedNATS(t)

	js, err := nc.JetStream()
	if err != nil {
		t.Fatalf("SetupEmbeddedNATSWithStreams: JetStream: %v", err)
	}

	for _, svc := range services {
		cfg := natspkg.DefaultStreamConfig(svc)
		_, err := js.AddStream(cfg)
		if err != nil {
			t.Fatalf("SetupEmbeddedNATSWithStreams: AddStream %s: %v", svc, err)
		}
	}
	return nc
}

// ─────────────────────────────────────────────────────────────────────────────
// MsgPack publish/subscribe helpers
// ─────────────────────────────────────────────────────────────────────────────

// PublishMsgPack serializes payload to MsgPack and publishes to the subject
// via Core NATS. Injects tenantID and actorID headers.
func PublishMsgPack(t *testing.T, nc *gonats.Conn, subject, tenantID, actorID string, payload interface{}) {
	t.Helper()
	data, err := msgpack.Marshal(payload)
	if err != nil {
		t.Fatalf("PublishMsgPack: marshal: %v", err)
	}
	msg := &gonats.Msg{
		Subject: subject,
		Data:    data,
		Header:  gonats.Header{},
	}
	msg.Header.Set(tenant.HeaderTenantID, tenantID)
	msg.Header.Set(tenant.HeaderActorID, actorID)
	msg.Header.Set(tenant.HeaderRequestID, NewDeterministicRand(99).UUID())
	if err := nc.PublishMsg(msg); err != nil {
		t.Fatalf("PublishMsgPack: publish %s: %v", subject, err)
	}
}

// PublishEventMsgPack publishes a MsgPack-serialized event to JetStream.
func PublishEventMsgPack(t *testing.T, nc *gonats.Conn, subject, tenantID string, payload interface{}) {
	t.Helper()
	js, err := nc.JetStream()
	if err != nil {
		t.Fatalf("PublishEventMsgPack: JetStream: %v", err)
	}
	data, err := msgpack.Marshal(payload)
	if err != nil {
		t.Fatalf("PublishEventMsgPack: marshal: %v", err)
	}
	msg := &gonats.Msg{
		Subject: subject,
		Data:    data,
		Header:  gonats.Header{},
	}
	msg.Header.Set(tenant.HeaderTenantID, tenantID)
	if _, err := js.PublishMsg(msg); err != nil {
		t.Fatalf("PublishEventMsgPack: publish %s: %v", subject, err)
	}
}

// RequestMsgPack sends a Core NATS request with MsgPack payload and returns
// the reply message. Fails the test on timeout (default 3 seconds).
func RequestMsgPack(t *testing.T, nc *gonats.Conn, subject, tenantID, actorID string, payload interface{}) *gonats.Msg {
	t.Helper()
	data, err := msgpack.Marshal(payload)
	if err != nil {
		t.Fatalf("RequestMsgPack: marshal: %v", err)
	}
	msg := &gonats.Msg{
		Subject: subject,
		Data:    data,
		Header:  gonats.Header{},
	}
	msg.Header.Set(tenant.HeaderTenantID, tenantID)
	msg.Header.Set(tenant.HeaderActorID, actorID)
	msg.Header.Set(tenant.HeaderRequestID, NewDeterministicRand(100).UUID())

	reply, err := nc.RequestMsg(msg, 3*time.Second)
	if err != nil {
		t.Fatalf("RequestMsgPack: request %s: %v", subject, err)
	}
	return reply
}

// UnmarshalMsgPack deserializes MsgPack data from a NATS message into dst.
func UnmarshalMsgPack(t *testing.T, msg *gonats.Msg, dst interface{}) {
	t.Helper()
	if err := msgpack.Unmarshal(msg.Data, dst); err != nil {
		t.Fatalf("UnmarshalMsgPack: unmarshal: %v", err)
	}
}

// SubscribeAndRespond registers a Core NATS handler that responds with
// respPayload (MsgPack-serialized) to all requests on subject.
// Handler is unregistered via t.Cleanup().
func SubscribeAndRespond(t *testing.T, nc *gonats.Conn, subject string, respPayload interface{}) {
	t.Helper()
	data, err := msgpack.Marshal(respPayload)
	if err != nil {
		t.Fatalf("SubscribeAndRespond: marshal: %v", err)
	}
	sub, err := nc.Subscribe(subject, func(msg *gonats.Msg) {
		if err := msg.Respond(data); err != nil {
			// Non-fatal in handler — test will catch via timeout
			t.Logf("SubscribeAndRespond: respond error: %v", err)
		}
	})
	if err != nil {
		t.Fatalf("SubscribeAndRespond: subscribe %s: %v", subject, err)
	}
	t.Cleanup(func() { _ = sub.Unsubscribe() })
}

// SubscribeAndError registers a Core NATS handler that responds with an error
// envelope (MsgPack-encoded NATSError) to simulate service failures.
func SubscribeAndError(t *testing.T, nc *gonats.Conn, subject, errCode, errMsg string) {
	t.Helper()
	errPayload, err := msgpack.Marshal(map[string]string{"code": errCode, "message": errMsg})
	if err != nil {
		t.Fatalf("SubscribeAndError: marshal: %v", err)
	}
	sub, err := nc.Subscribe(subject, func(msg *gonats.Msg) {
		reply := &gonats.Msg{
			Data:   errPayload,
			Header: gonats.Header{"Nats-Status": []string{"error"}},
		}
		if err := msg.RespondMsg(reply); err != nil {
			t.Logf("SubscribeAndError: respond error: %v", err)
		}
	})
	if err != nil {
		t.Fatalf("SubscribeAndError: subscribe %s: %v", subject, err)
	}
	t.Cleanup(func() { _ = sub.Unsubscribe() })
}

// WaitForMessage subscribes to subject and blocks until a message arrives
// or timeout. Returns the received message. Fails test on timeout.
func WaitForMessage(t *testing.T, nc *gonats.Conn, subject string, timeout time.Duration) *gonats.Msg {
	t.Helper()
	ch := make(chan *gonats.Msg, 1)
	sub, err := nc.Subscribe(subject, func(msg *gonats.Msg) {
		select {
		case ch <- msg:
		default:
		}
	})
	if err != nil {
		t.Fatalf("WaitForMessage: subscribe %s: %v", subject, err)
	}
	defer func() { _ = sub.Unsubscribe() }()

	select {
	case msg := <-ch:
		return msg
	case <-time.After(timeout):
		t.Fatalf("WaitForMessage: timed out waiting for message on %s", subject)
		return nil
	}
}

// ─────────────────────────────────────────────────────────────────────────────
// NATS event payload factories
// ─────────────────────────────────────────────────────────────────────────────

// NATSEventPayload is a generic event envelope for test payload construction.
type NATSEventPayload struct {
	EventID   string      `msgpack:"event_id"`
	EventType string      `msgpack:"event_type"`
	TenantID  string      `msgpack:"tenant_id"`
	ActorID   string      `msgpack:"actor_id"`
	Timestamp string      `msgpack:"timestamp"`
	Payload   interface{} `msgpack:"payload"`
}

// NewNATSEventPayload creates a MsgPack-ready event envelope.
func NewNATSEventPayload(eventType, tenantID, actorID string, payload interface{}) *NATSEventPayload {
	rng := NewDeterministicRand(101)
	return &NATSEventPayload{
		EventID:   rng.UUID(),
		EventType: eventType,
		TenantID:  tenantID,
		ActorID:   actorID,
		Timestamp: time.Now().UTC().Format(time.RFC3339Nano),
		Payload:   payload,
	}
}

// MarshalNATSEvent serializes a NATSEventPayload to MsgPack bytes.
// Returns bytes suitable for a gonats.Msg.Data field.
func MarshalNATSEvent(t *testing.T, evt *NATSEventPayload) []byte {
	t.Helper()
	data, err := msgpack.Marshal(evt)
	if err != nil {
		t.Fatalf("MarshalNATSEvent: %v", err)
	}
	return data
}

// BuildTenantSubject builds a NATS subject for a tenant-scoped RPC request.
// Format: tenant.{tenantID}.{service}.{entity}.request.{action}
func BuildTenantSubject(tenantID, service, entity, msgType, action string) string {
	return fmt.Sprintf("tenant.%s.%s.%s.%s.%s", tenantID, service, entity, msgType, action)
}

// ─────────────────────────────────────────────────────────────────────────────
// NATS Client wrapper for tests
// ─────────────────────────────────────────────────────────────────────────────

// NewTestNATSClient creates a natspkg.Client connected to the given nc connection URL.
// Used when the service under test requires a pkg/nats.Client rather than raw *nats.Conn.
func NewTestNATSClient(t *testing.T, nc *gonats.Conn) *natspkg.Client {
	t.Helper()
	ctx := context.Background()
	client, err := natspkg.NewClient(ctx, natspkg.WithURL(nc.ConnectedUrl()), natspkg.WithName("test-client"))
	if err != nil {
		t.Fatalf("NewTestNATSClient: %v", err)
	}
	t.Cleanup(func() { _ = client.Drain() })
	return client
}

// ─────────────────────────────────────────────────────────────────────────────
// Invalid NATS message fixtures
// ─────────────────────────────────────────────────────────────────────────────

// MalformedMsgPackBytes returns bytes that are not valid MsgPack.
func MalformedMsgPackBytes() []byte {
	return []byte{0xff, 0xfe, 0x00, 0x01, 0x02} // random invalid bytes
}

// MissingTenantMsg creates a NATS message with no X-Tenant-Id header.
func MissingTenantMsg(subject string, payload interface{}) (*gonats.Msg, error) {
	data, err := msgpack.Marshal(payload)
	if err != nil {
		return nil, err
	}
	return &gonats.Msg{
		Subject: subject,
		Data:    data,
		Header:  gonats.Header{},
	}, nil
}

// OversizedPayloadBytes generates a payload that exceeds a typical NATS max size.
// Default NATS max message size is 1MB.
func OversizedPayloadBytes(sizeBytes int) []byte {
	b := make([]byte, sizeBytes)
	for i := range b {
		b[i] = 0x41 // 'A'
	}
	return b
}
