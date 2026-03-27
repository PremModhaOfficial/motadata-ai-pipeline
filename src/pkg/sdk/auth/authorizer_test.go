// [traces-to: sdk]
package auth

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	sdknats "github.com/motadata/platform/pkg/sdk/nats"
	"github.com/motadata/platform/pkg/sdk/tenant"
	"github.com/nats-io/nats-server/v2/server"
	"github.com/nats-io/nats.go"
)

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

func TestAuthorizer_DevMode(t *testing.T) {
	a := &Authorizer{devMode: true}
	tc := tenant.TenantContext{TenantID: "t1", UserID: "u1", Roles: []string{"admin"}}

	allowed, err := a.Evaluate(context.Background(), tc, "incident", "create", nil)
	if err != nil {
		t.Fatalf("Evaluate() error = %v", err)
	}
	if !allowed {
		t.Error("expected allowed=true in dev mode")
	}
}

func TestAuthorizer_Allowed(t *testing.T) {
	ns := startTestServer(t)
	ctx := context.Background()

	client, err := sdknats.NewNATSClient(ctx, sdknats.WithURL(ns.ClientURL()))
	if err != nil {
		t.Fatalf("connect: %v", err)
	}
	defer client.Drain()

	// Mock permission-service.
	_, err = client.Conn().QueueSubscribe(
		"tenant.*.permission.policy.request.evaluate",
		"permission-evaluate",
		func(msg *nats.Msg) {
			resp := EvaluateResponse{Allowed: true}
			data, _ := json.Marshal(resp)
			_ = msg.Respond(data)
		},
	)
	if err != nil {
		t.Fatalf("subscribe: %v", err)
	}

	a := NewAuthorizer(client, WithDevMode(false))
	tc := tenant.TenantContext{TenantID: "t1", UserID: "u1", Roles: []string{"admin"}}

	allowed, err := a.Evaluate(ctx, tc, "incident", "create", nil)
	if err != nil {
		t.Fatalf("Evaluate() error = %v", err)
	}
	if !allowed {
		t.Error("expected allowed=true")
	}
}

func TestAuthorizer_Denied(t *testing.T) {
	ns := startTestServer(t)
	ctx := context.Background()

	client, err := sdknats.NewNATSClient(ctx, sdknats.WithURL(ns.ClientURL()))
	if err != nil {
		t.Fatalf("connect: %v", err)
	}
	defer client.Drain()

	// Mock permission-service denying access.
	_, err = client.Conn().QueueSubscribe(
		"tenant.*.permission.policy.request.evaluate",
		"permission-evaluate",
		func(msg *nats.Msg) {
			resp := EvaluateResponse{Allowed: false, Reason: "insufficient permissions"}
			data, _ := json.Marshal(resp)
			_ = msg.Respond(data)
		},
	)
	if err != nil {
		t.Fatalf("subscribe: %v", err)
	}

	a := NewAuthorizer(client, WithDevMode(false))
	tc := tenant.TenantContext{TenantID: "t1", UserID: "u1", Roles: []string{"viewer"}}

	allowed, err := a.Evaluate(ctx, tc, "incident", "delete", nil)
	if err == nil {
		t.Error("expected error for denied access")
	}
	if allowed {
		t.Error("expected allowed=false")
	}
}

func TestAuthorizer_IsDevMode(t *testing.T) {
	a := NewAuthorizer(nil, WithDevMode(true))
	if !a.IsDevMode() {
		t.Error("expected dev mode to be true")
	}

	a2 := NewAuthorizer(nil, WithDevMode(false))
	if a2.IsDevMode() {
		t.Error("expected dev mode to be false")
	}
}
