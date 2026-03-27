// [traces-to: sdk]
package nats

import (
	"context"
	"testing"
	"time"

	"github.com/motadata/platform/pkg/sdk/tenant"
	"github.com/nats-io/nats-server/v2/server"
	"github.com/nats-io/nats.go"
	"github.com/nats-io/nats.go/jetstream"
)

// startTestServer starts an embedded NATS server with JetStream enabled.
func startTestServer(t *testing.T) *server.Server {
	t.Helper()
	opts := &server.Options{
		Port:      -1,
		JetStream: true,
		StoreDir:  t.TempDir(),
	}
	ns, err := server.NewServer(opts)
	if err != nil {
		t.Fatalf("start test server: %v", err)
	}
	ns.Start()
	if !ns.ReadyForConnections(5 * time.Second) {
		t.Fatal("nats server not ready")
	}
	t.Cleanup(ns.Shutdown)
	return ns
}

func TestNewNATSClient(t *testing.T) {
	ns := startTestServer(t)

	client, err := NewNATSClient(context.Background(), WithURL(ns.ClientURL()))
	if err != nil {
		t.Fatalf("NewNATSClient() error = %v", err)
	}
	defer client.Drain()

	if !client.IsConnected() {
		t.Error("expected client to be connected")
	}
}

func TestNewNATSClient_BadURL(t *testing.T) {
	_, err := NewNATSClient(context.Background(),
		WithURL("nats://127.0.0.1:1"),
		WithMaxReconnects(0),
	)
	if err == nil {
		t.Error("expected connection error")
	}
}

func TestRequest(t *testing.T) {
	ns := startTestServer(t)

	client, err := NewNATSClient(context.Background(), WithURL(ns.ClientURL()))
	if err != nil {
		t.Fatalf("connect: %v", err)
	}
	defer client.Drain()

	// Set up a responder.
	_, err = client.nc.QueueSubscribe("test.subject", "test-group", func(msg *nats.Msg) {
		_ = msg.Respond([]byte("pong"))
	})
	if err != nil {
		t.Fatalf("subscribe: %v", err)
	}

	resp, err := client.Request(context.Background(), "test.subject", []byte("ping"))
	if err != nil {
		t.Fatalf("Request() error = %v", err)
	}
	if string(resp) != "pong" {
		t.Errorf("Request() = %q, want %q", string(resp), "pong")
	}
}

func TestRequest_Timeout(t *testing.T) {
	ns := startTestServer(t)

	client, err := NewNATSClient(context.Background(),
		WithURL(ns.ClientURL()),
		WithRequestTimeout(50*time.Millisecond),
	)
	if err != nil {
		t.Fatalf("connect: %v", err)
	}
	defer client.Drain()

	_, err = client.Request(context.Background(), "no.responder", []byte("ping"))
	if err == nil {
		t.Error("expected timeout error")
	}
}

func TestPublishEvent(t *testing.T) {
	ns := startTestServer(t)
	ctx := context.Background()

	client, err := NewNATSClient(ctx, WithURL(ns.ClientURL()))
	if err != nil {
		t.Fatalf("connect: %v", err)
	}
	defer client.Drain()

	// Create stream first.
	err = client.EnsureStream(ctx, jetstream.StreamConfig{
		Name:     "TEST",
		Subjects: []string{"tenant.*.test.*.event.>"},
	})
	if err != nil {
		t.Fatalf("EnsureStream() error = %v", err)
	}

	// Publish event.
	ack, err := client.PublishEvent(ctx, "tenant.t1.test.entity.event.created", []byte(`{"id":"1"}`), "1-created-1")
	if err != nil {
		t.Fatalf("PublishEvent() error = %v", err)
	}
	if ack == nil {
		t.Error("expected non-nil ack")
	}
}

func TestPublishEvent_MissingMsgID(t *testing.T) {
	ns := startTestServer(t)

	client, err := NewNATSClient(context.Background(), WithURL(ns.ClientURL()))
	if err != nil {
		t.Fatalf("connect: %v", err)
	}
	defer client.Drain()

	_, err = client.PublishEvent(context.Background(), "test.subject", []byte("data"), "")
	if err == nil {
		t.Error("expected error for empty message ID")
	}
}

func TestQueueSubscribeRequest(t *testing.T) {
	ns := startTestServer(t)

	client, err := NewNATSClient(context.Background(), WithURL(ns.ClientURL()))
	if err != nil {
		t.Fatalf("connect: %v", err)
	}
	defer client.Drain()

	received := make(chan string, 1)
	_, err = client.QueueSubscribeRequest("test.rpc", "test-group", func(msg *nats.Msg) {
		received <- string(msg.Data)
		_ = msg.Respond([]byte("ok"))
	})
	if err != nil {
		t.Fatalf("QueueSubscribeRequest() error = %v", err)
	}

	resp, err := client.Request(context.Background(), "test.rpc", []byte("hello"))
	if err != nil {
		t.Fatalf("Request() error = %v", err)
	}
	if string(resp) != "ok" {
		t.Errorf("response = %q, want ok", string(resp))
	}

	select {
	case got := <-received:
		if got != "hello" {
			t.Errorf("received = %q, want hello", got)
		}
	case <-time.After(2 * time.Second):
		t.Error("timeout waiting for message")
	}
}

func TestEnsureStream(t *testing.T) {
	ns := startTestServer(t)
	ctx := context.Background()

	client, err := NewNATSClient(ctx, WithURL(ns.ClientURL()))
	if err != nil {
		t.Fatalf("connect: %v", err)
	}
	defer client.Drain()

	cfg := BuildStreamConfig("INCIDENT_CORE", "incident-core")
	cfg.Replicas = 1 // Single node in test

	err = client.EnsureStream(ctx, cfg)
	if err != nil {
		t.Fatalf("EnsureStream() error = %v", err)
	}

	// Idempotent: call again.
	err = client.EnsureStream(ctx, cfg)
	if err != nil {
		t.Fatalf("EnsureStream() second call error = %v", err)
	}
}

func TestDrain_NilConn(t *testing.T) {
	c := &NATSClient{}
	if err := c.Drain(); err != nil {
		t.Errorf("Drain() on nil conn should not error: %v", err)
	}
}

func TestBuildSubject(t *testing.T) {
	tests := []struct {
		name     string
		tenantID string
		service  string
		entity   string
		msgType  string
		action   string
		want     string
	}{
		{
			name:     "request subject",
			tenantID: "t1",
			service:  "incident-core",
			entity:   "incident",
			msgType:  "request",
			action:   "create",
			want:     "tenant.t1.incident-core.incident.request.create",
		},
		{
			name:     "event subject",
			tenantID: "t2",
			service:  "incident-collab",
			entity:   "comment",
			msgType:  "event",
			action:   "created",
			want:     "tenant.t2.incident-collab.comment.event.created",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := BuildSubject(tt.tenantID, tt.service, tt.entity, tt.msgType, tt.action)
			if got != tt.want {
				t.Errorf("BuildSubject() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestBuildStreamConfig(t *testing.T) {
	cfg := BuildStreamConfig("INCIDENT_CORE", "incident-core")
	if cfg.Name != "INCIDENT_CORE" {
		t.Errorf("Name = %q, want INCIDENT_CORE", cfg.Name)
	}
	if len(cfg.Subjects) != 1 || cfg.Subjects[0] != "tenant.*.incident-core.*.event.>" {
		t.Errorf("Subjects = %v, unexpected", cfg.Subjects)
	}
	if cfg.Retention != jetstream.WorkQueuePolicy {
		t.Error("expected WorkQueuePolicy retention")
	}
}

func TestInjectAndExtractHeaders(t *testing.T) {
	tc := tenant.TenantContext{
		TenantID:  "tenant-abc",
		UserID:    "user-123",
		Roles:     []string{"admin", "editor"},
		RequestID: "req-xyz",
	}

	msg := &nats.Msg{Subject: "test"}
	InjectHeaders(msg, tc)

	got, err := ExtractHeaders(msg)
	if err != nil {
		t.Fatalf("ExtractHeaders() error = %v", err)
	}
	if got.TenantID != tc.TenantID {
		t.Errorf("TenantID = %q, want %q", got.TenantID, tc.TenantID)
	}
	if got.UserID != tc.UserID {
		t.Errorf("UserID = %q, want %q", got.UserID, tc.UserID)
	}
	if got.RequestID != tc.RequestID {
		t.Errorf("RequestID = %q, want %q", got.RequestID, tc.RequestID)
	}
	if len(got.Roles) != 2 || got.Roles[0] != "admin" {
		t.Errorf("Roles = %v, unexpected", got.Roles)
	}
}

func TestExtractHeaders_MissingTenant(t *testing.T) {
	msg := &nats.Msg{Subject: "test", Header: make(nats.Header)}
	_, err := ExtractHeaders(msg)
	if err == nil {
		t.Error("expected error for missing tenant header")
	}
}
