//go:build integration

// Package containers provides embedded NATS server helper for integration tests.
// [traces-to: ALL]
package containers

import (
	"context"
	"fmt"
	"testing"
	"time"

	gonats "github.com/nats-io/nats.go"
	natsserver "github.com/nats-io/nats-server/v2/server"

	natspkg "github.com/motadata/platform/pkg/nats"
)

// EmbeddedNATS wraps an in-process NATS server with JetStream.
type EmbeddedNATS struct {
	Server *natsserver.Server
	URL    string
}

// SetupEmbeddedNATS starts an in-process NATS server with JetStream enabled.
// Returns the server wrapper and a raw NATS connection.
// Registers t.Cleanup() for shutdown.
func SetupEmbeddedNATS(t *testing.T) (*EmbeddedNATS, *gonats.Conn) {
	t.Helper()

	opts := &natsserver.Options{
		Host:      "127.0.0.1",
		Port:      -1,
		JetStream: true,
		NoLog:     true,
		NoSigs:    true,
	}
	srv, err := natsserver.NewServer(opts)
	if err != nil {
		t.Fatalf("SetupEmbeddedNATS: create server: %v", err)
	}
	srv.Start()
	if !srv.ReadyForConnections(5 * time.Second) {
		t.Fatal("SetupEmbeddedNATS: server not ready")
	}

	url := fmt.Sprintf("nats://%s", srv.Addr().String())
	nc, err := gonats.Connect(url, gonats.MaxReconnects(5))
	if err != nil {
		srv.Shutdown()
		t.Fatalf("SetupEmbeddedNATS: connect: %v", err)
	}

	en := &EmbeddedNATS{Server: srv, URL: url}

	t.Cleanup(func() {
		if nc.IsConnected() {
			_ = nc.Drain()
		}
		srv.Shutdown()
		srv.WaitForShutdown()
	})

	return en, nc
}

// SetupEmbeddedNATSWithStreams creates an embedded server and pre-creates
// JetStream WorkQueue streams for given service names.
func SetupEmbeddedNATSWithStreams(t *testing.T, services ...string) (*EmbeddedNATS, *gonats.Conn) {
	t.Helper()
	en, nc := SetupEmbeddedNATS(t)

	js, err := nc.JetStream()
	if err != nil {
		t.Fatalf("SetupEmbeddedNATSWithStreams: JetStream: %v", err)
	}

	for _, svc := range services {
		cfg := natspkg.DefaultStreamConfig(svc)
		if _, err := js.AddStream(cfg); err != nil {
			t.Fatalf("SetupEmbeddedNATSWithStreams: AddStream %s: %v", svc, err)
		}
	}

	return en, nc
}

// NewPkgNATSClient creates a pkg/nats.Client connected to the embedded server.
func NewPkgNATSClient(t *testing.T, url string) *natspkg.Client {
	t.Helper()
	ctx := context.Background()
	client, err := natspkg.NewClient(ctx,
		natspkg.WithURL(url),
		natspkg.WithName("integration-test-client"),
	)
	if err != nil {
		t.Fatalf("NewPkgNATSClient: %v", err)
	}
	t.Cleanup(func() { _ = client.Drain() })
	return client
}
