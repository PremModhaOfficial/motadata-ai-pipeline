//go:build contract

// Package helpers provides shared utilities for contract tests.
// Embedded NATS server, schema validation, multi-tenant fixture builders.
// [traces-to: ALL]
package helpers

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/google/uuid"
	natsserver "github.com/nats-io/nats-server/v2/server"
	gonats "github.com/nats-io/nats.go"
	"github.com/vmihailenco/msgpack/v5"
)

// StartEmbeddedNATS starts an embedded NATS server with JetStream enabled.
// The server is stopped via t.Cleanup. Returns the server URL.
func StartEmbeddedNATS(t *testing.T) string {
	t.Helper()

	opts := &natsserver.Options{
		Host:           "127.0.0.1",
		Port:           -1, // random available port
		JetStream:      true,
		JetStreamDomain: "test",
		StoreDir:       t.TempDir(),
		NoLog:          true,
		NoSigs:         true,
	}

	srv, err := natsserver.NewServer(opts)
	if err != nil {
		t.Fatalf("StartEmbeddedNATS: new server: %v", err)
	}

	go srv.Start()
	if !srv.ReadyForConnections(5 * time.Second) {
		t.Fatal("StartEmbeddedNATS: server not ready")
	}

	t.Cleanup(func() {
		srv.Shutdown()
	})

	return fmt.Sprintf("nats://%s", srv.Addr())
}

// ConnectNATS connects to a NATS server and registers cleanup.
func ConnectNATS(t *testing.T, url string) *gonats.Conn {
	t.Helper()

	nc, err := gonats.Connect(url)
	if err != nil {
		t.Fatalf("ConnectNATS: %v", err)
	}

	t.Cleanup(func() {
		nc.Drain() //nolint:errcheck
	})

	return nc
}

// ConnectJetStream returns a JetStream context from a NATS connection.
func ConnectJetStream(t *testing.T, nc *gonats.Conn) gonats.JetStreamContext {
	t.Helper()

	js, err := nc.JetStream()
	if err != nil {
		t.Fatalf("ConnectJetStream: %v", err)
	}

	return js
}

// EnsureStream creates a JetStream stream idempotently.
func EnsureStream(t *testing.T, js gonats.JetStreamContext, cfg *gonats.StreamConfig) {
	t.Helper()

	_, err := js.AddStream(cfg)
	if err != nil {
		// Stream may already exist from a parallel test; ignore dup error
		if !isStreamAlreadyExistsErr(err) {
			t.Fatalf("EnsureStream %s: %v", cfg.Name, err)
		}
	}
}

func isStreamAlreadyExistsErr(err error) bool {
	return err != nil && (err.Error() == "stream name already in use" ||
		err == gonats.ErrStreamNameAlreadyInUse)
}

// MarshalMsgPack serializes a value to MsgPack and fails the test on error.
func MarshalMsgPack(t *testing.T, v interface{}) []byte {
	t.Helper()

	data, err := msgpack.Marshal(v)
	if err != nil {
		t.Fatalf("MarshalMsgPack: %v", err)
	}

	return data
}

// UnmarshalMsgPack deserializes MsgPack bytes into v and fails the test on error.
func UnmarshalMsgPack(t *testing.T, data []byte, v interface{}) {
	t.Helper()

	if err := msgpack.Unmarshal(data, v); err != nil {
		t.Fatalf("UnmarshalMsgPack: %v", err)
	}
}

// RequestReply performs a synchronous NATS request-reply, returning the reply.
// Fails the test on timeout or error.
func RequestReply(t *testing.T, nc *gonats.Conn, subject string, payload []byte, timeout time.Duration) *gonats.Msg {
	t.Helper()

	reply, err := nc.Request(subject, payload, timeout)
	if err != nil {
		t.Fatalf("RequestReply(%s): %v", subject, err)
	}

	return reply
}

// PublishJetStream publishes a message to JetStream and waits for ack.
func PublishJetStream(t *testing.T, js gonats.JetStreamContext, subject string, data []byte) *gonats.PubAck {
	t.Helper()

	ack, err := js.Publish(subject, data)
	if err != nil {
		t.Fatalf("PublishJetStream(%s): %v", subject, err)
	}

	return ack
}

// TenantContext holds multi-tenant test context.
type TenantContext struct {
	TenantID  string
	ActorID   string
	RequestID string
}

// NewTenantContext creates a test tenant context with random IDs.
func NewTenantContext() *TenantContext {
	return &TenantContext{
		TenantID:  uuid.New().String()[:8],
		ActorID:   uuid.New().String(),
		RequestID: uuid.New().String(),
	}
}

// NewTenantContextFixed creates a tenant context with deterministic IDs for Pact files.
func NewTenantContextFixed(tenantID, actorID string) *TenantContext {
	return &TenantContext{
		TenantID:  tenantID,
		ActorID:   actorID,
		RequestID: "00000000-0000-0000-0000-000000000001",
	}
}

// BuildSubject builds a NATS request subject.
// Format: tenant.{tenant_id}.{service}.{entity}.request.{action}
func BuildSubject(tenantID, service, entity, action string) string {
	return fmt.Sprintf("tenant.%s.%s.%s.request.%s", tenantID, service, entity, action)
}

// BuildEventSubject builds a NATS event subject.
// Format: tenant.{tenant_id}.{service}.{entity}.event.{action}
func BuildEventSubject(tenantID, service, entity, action string) string {
	return fmt.Sprintf("tenant.%s.%s.%s.event.%s", tenantID, service, entity, action)
}

// InjectHeaders sets standard NATS message headers for a request.
func InjectHeaders(msg *gonats.Msg, tc *TenantContext) {
	if msg.Header == nil {
		msg.Header = gonats.Header{}
	}
	msg.Header.Set("X-Tenant-ID", tc.TenantID)
	msg.Header.Set("X-Actor-ID", tc.ActorID)
	msg.Header.Set("X-Request-ID", tc.RequestID)
	msg.Header.Set("Content-Type", "application/x-msgpack")
}

// RegisterRPCHandler registers a core NATS QueueSubscribe handler for RPC.
// Returns a cleanup function. Handler receives and responds.
func RegisterRPCHandler(
	t *testing.T,
	nc *gonats.Conn,
	subject, queue string,
	handler func(msg *gonats.Msg),
) {
	t.Helper()

	sub, err := nc.QueueSubscribe(subject, queue, handler)
	if err != nil {
		t.Fatalf("RegisterRPCHandler(%s): %v", subject, err)
	}

	t.Cleanup(func() {
		sub.Unsubscribe() //nolint:errcheck
	})
}

// NATSResponse is the standard NATS response envelope (MsgPack).
type NATSResponse struct {
	RequestID string      `msgpack:"request_id"`
	Success   bool        `msgpack:"success"`
	Data      interface{} `msgpack:"data"`
	Error     *NATSError  `msgpack:"error"`
	Meta      *PageMeta   `msgpack:"meta"`
}

// NATSError represents a NATS error in a response (MsgPack).
type NATSError struct {
	Code    string `msgpack:"code"`
	Message string `msgpack:"message"`
}

// NATSEvent is the standard event envelope (MsgPack, JetStream).
type NATSEvent struct {
	EventID   string      `msgpack:"event_id"`
	EventType string      `msgpack:"event_type"`
	TenantID  string      `msgpack:"tenant_id"`
	ActorID   string      `msgpack:"actor_id"`
	Timestamp string      `msgpack:"timestamp"`
	Payload   interface{} `msgpack:"payload"`
}

// PageMeta is pagination metadata in a list response.
type PageMeta struct {
	Page     int `msgpack:"page"`
	PageSize int `msgpack:"page_size"`
	Total    int `msgpack:"total"`
}

// RespondMsgPack sends a MsgPack-encoded response to a NATS message.
func RespondMsgPack(t *testing.T, msg *gonats.Msg, v interface{}) {
	t.Helper()

	data := MarshalMsgPack(t, v)
	if err := msg.Respond(data); err != nil {
		t.Errorf("RespondMsgPack: %v", err)
	}
}

// DecodeNATSEvent deserializes MsgPack bytes into a NATSEvent.
func DecodeNATSEvent(data []byte, evt *NATSEvent) error {
	return msgpack.Unmarshal(data, evt)
}

// WaitForMessage subscribes to a subject and waits for the first message.
// Useful for verifying JetStream event delivery in contract tests.
func WaitForMessage(t *testing.T, nc *gonats.Conn, subject string, timeout time.Duration) *gonats.Msg {
	t.Helper()

	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	t.Cleanup(cancel)

	ch := make(chan *gonats.Msg, 1)
	sub, err := nc.Subscribe(subject, func(msg *gonats.Msg) {
		select {
		case ch <- msg:
		default:
		}
	})
	if err != nil {
		t.Fatalf("WaitForMessage subscribe(%s): %v", subject, err)
	}
	defer sub.Unsubscribe() //nolint:errcheck

	select {
	case msg := <-ch:
		return msg
	case <-ctx.Done():
		t.Fatalf("WaitForMessage: timeout waiting for message on %s", subject)
		return nil
	}
}
