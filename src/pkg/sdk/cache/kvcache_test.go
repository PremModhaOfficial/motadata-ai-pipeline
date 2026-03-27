// [traces-to: sdk]
package cache

import (
	"context"
	"testing"
	"time"

	sdkerrors "github.com/motadata/platform/pkg/sdk/errors"
	"github.com/nats-io/nats-server/v2/server"
	"github.com/nats-io/nats.go"
	"github.com/nats-io/nats.go/jetstream"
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

type testItem struct {
	Name  string `json:"name"`
	Value int    `json:"value"`
}

func TestKVCache_PutAndGet(t *testing.T) {
	ns := startTestServer(t)
	ctx := context.Background()

	nc, err := nats.Connect(ns.ClientURL())
	if err != nil {
		t.Fatalf("connect: %v", err)
	}
	defer nc.Close()

	js, err := jetstream.New(nc)
	if err != nil {
		t.Fatalf("jetstream: %v", err)
	}

	cache, err := NewKVCache[testItem](ctx, js, "test-cache", 1*time.Minute)
	if err != nil {
		t.Fatalf("NewKVCache() error = %v", err)
	}

	item := testItem{Name: "test", Value: 42}
	if err := cache.Put(ctx, "key1", item); err != nil {
		t.Fatalf("Put() error = %v", err)
	}

	got, err := cache.Get(ctx, "key1")
	if err != nil {
		t.Fatalf("Get() error = %v", err)
	}
	if got.Name != "test" || got.Value != 42 {
		t.Errorf("Get() = %+v, want {test 42}", got)
	}
}

func TestKVCache_GetMissing(t *testing.T) {
	ns := startTestServer(t)
	ctx := context.Background()

	nc, err := nats.Connect(ns.ClientURL())
	if err != nil {
		t.Fatalf("connect: %v", err)
	}
	defer nc.Close()

	js, err := jetstream.New(nc)
	if err != nil {
		t.Fatalf("jetstream: %v", err)
	}

	cache, err := NewKVCache[testItem](ctx, js, "test-cache-miss", 1*time.Minute)
	if err != nil {
		t.Fatalf("NewKVCache() error = %v", err)
	}

	_, err = cache.Get(ctx, "nonexistent")
	if err == nil {
		t.Error("expected error for missing key")
	}
	if !sdkerrors.Is(err, sdkerrors.ErrNotFound) {
		t.Errorf("expected ErrNotFound, got: %v", err)
	}
}

func TestKVCache_Delete(t *testing.T) {
	ns := startTestServer(t)
	ctx := context.Background()

	nc, err := nats.Connect(ns.ClientURL())
	if err != nil {
		t.Fatalf("connect: %v", err)
	}
	defer nc.Close()

	js, err := jetstream.New(nc)
	if err != nil {
		t.Fatalf("jetstream: %v", err)
	}

	cache, err := NewKVCache[testItem](ctx, js, "test-cache-del", 1*time.Minute)
	if err != nil {
		t.Fatalf("NewKVCache() error = %v", err)
	}

	item := testItem{Name: "delete-me", Value: 1}
	if err := cache.Put(ctx, "del-key", item); err != nil {
		t.Fatalf("Put() error = %v", err)
	}

	if err := cache.Delete(ctx, "del-key"); err != nil {
		t.Fatalf("Delete() error = %v", err)
	}

	_, err = cache.Get(ctx, "del-key")
	if err == nil {
		t.Error("expected error after delete")
	}
}
