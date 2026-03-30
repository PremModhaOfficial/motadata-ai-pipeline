//go:build integration

// Package containers provides common integration test utilities.
// [traces-to: ALL]
package containers

import (
	"fmt"
	"testing"
	"time"

	gonats "github.com/nats-io/nats.go"
	"github.com/vmihailenco/msgpack/v5"

	"github.com/motadata/platform/pkg/tenant"
)

// TestTenantA is the primary test tenant ID.
const TestTenantA = "t_aabbccdd"

// TestTenantB is the secondary test tenant for isolation verification.
const TestTenantB = "t_11223344"

// TenantASchema returns the schema name for TestTenantA.
func TenantASchema() string { return tenant.SchemaName(TestTenantA) }

// TenantBSchema() returns the schema name for TestTenantB.
func TenantBSchema() string { return tenant.SchemaName(TestTenantB) }

// RequestMsgPack sends a Core NATS request with MsgPack payload and tenant headers.
func RequestMsgPack(t *testing.T, nc *gonats.Conn, subject, tenantID string, payload interface{}) *gonats.Msg {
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
	msg.Header.Set(tenant.HeaderActorID, "test-actor")
	msg.Header.Set(tenant.HeaderRequestID, fmt.Sprintf("req-%d", time.Now().UnixNano()))

	reply, err := nc.RequestMsg(msg, 5*time.Second)
	if err != nil {
		t.Fatalf("RequestMsgPack: request %s: %v", subject, err)
	}
	return reply
}

// UnmarshalReply decodes a MsgPack reply into dst.
func UnmarshalReply(t *testing.T, msg *gonats.Msg, dst interface{}) {
	t.Helper()
	if err := msgpack.Unmarshal(msg.Data, dst); err != nil {
		t.Fatalf("UnmarshalReply: %v", err)
	}
}

// WaitForJetStreamMsg subscribes to a JetStream subject and waits for a message.
func WaitForJetStreamMsg(t *testing.T, nc *gonats.Conn, subject, queue string, timeout time.Duration) *gonats.Msg {
	t.Helper()
	js, err := nc.JetStream()
	if err != nil {
		t.Fatalf("WaitForJetStreamMsg: JetStream: %v", err)
	}

	ch := make(chan *gonats.Msg, 1)
	sub, err := js.QueueSubscribe(subject, queue, func(msg *gonats.Msg) {
		_ = msg.Ack()
		select {
		case ch <- msg:
		default:
		}
	})
	if err != nil {
		t.Fatalf("WaitForJetStreamMsg: subscribe %s: %v", subject, err)
	}
	t.Cleanup(func() { _ = sub.Unsubscribe() })

	select {
	case msg := <-ch:
		return msg
	case <-time.After(timeout):
		t.Fatalf("WaitForJetStreamMsg: timeout on %s after %s", subject, timeout)
		return nil
	}
}

// PublishJetStreamEvent publishes a MsgPack event to JetStream.
func PublishJetStreamEvent(t *testing.T, nc *gonats.Conn, subject, tenantID string, payload interface{}) {
	t.Helper()
	js, err := nc.JetStream()
	if err != nil {
		t.Fatalf("PublishJetStreamEvent: JetStream: %v", err)
	}
	data, err := msgpack.Marshal(payload)
	if err != nil {
		t.Fatalf("PublishJetStreamEvent: marshal: %v", err)
	}
	msg := &gonats.Msg{
		Subject: subject,
		Data:    data,
		Header:  gonats.Header{},
	}
	msg.Header.Set(tenant.HeaderTenantID, tenantID)
	if _, err := js.PublishMsg(msg); err != nil {
		t.Fatalf("PublishJetStreamEvent: publish %s: %v", subject, err)
	}
}

