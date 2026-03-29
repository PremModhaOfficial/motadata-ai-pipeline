// [traces-to: ALL]
package cache

import (
	"context"
	"testing"
	"time"

	gonats "github.com/nats-io/nats.go"
	"github.com/vmihailenco/msgpack/v5"
)

func TestNewCache(t *testing.T) {
	c := NewCache(1024 * 1024) // 1MB
	if c == nil {
		t.Fatal("NewCache returned nil")
	}
}

func TestCache_SetAndGet(t *testing.T) {
	c := NewCache(1024 * 1024)
	err := c.Set("tid-1", "users", "uid-1", []byte("test-data"), 60*time.Second)
	if err != nil {
		t.Fatalf("Set() error: %v", err)
	}

	val, ok := c.Get("tid-1", "users", "uid-1")
	if !ok {
		t.Fatal("Get() returned false")
	}
	if string(val) != "test-data" {
		t.Errorf("Get() = %q, want %q", string(val), "test-data")
	}
}

func TestCache_GetMiss(t *testing.T) {
	c := NewCache(1024 * 1024)
	_, ok := c.Get("tid-1", "users", "nonexistent")
	if ok {
		t.Error("Get() should return false for miss")
	}
}

func TestCache_Delete(t *testing.T) {
	c := NewCache(1024 * 1024)
	c.Set("tid-1", "users", "uid-1", []byte("data"), 60*time.Second)
	c.Delete("tid-1", "users", "uid-1")
	_, ok := c.Get("tid-1", "users", "uid-1")
	if ok {
		t.Error("Get() should return false after Delete()")
	}
}

func TestCache_Clear(t *testing.T) {
	c := NewCache(1024 * 1024)
	c.Set("tid-1", "users", "uid-1", []byte("data"), 60*time.Second)
	c.Set("tid-1", "users", "uid-2", []byte("data2"), 60*time.Second)
	c.Clear()
	if c.EntryCount() != 0 {
		t.Errorf("EntryCount() = %d, want 0 after Clear()", c.EntryCount())
	}
}

func TestBuildKey(t *testing.T) {
	tests := []struct {
		name     string
		tenantID string
		table    string
		id       string
		want     string
	}{
		{name: "normal", tenantID: "tid-1", table: "users", id: "uid-1", want: "tid-1:users:uid-1"},
		{name: "empty", tenantID: "", table: "", id: "", want: "::"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := BuildKey(tt.tenantID, tt.table, tt.id)
			if got != tt.want {
				t.Errorf("BuildKey() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestCache_TenantIsolation(t *testing.T) {
	c := NewCache(1024 * 1024)
	c.Set("tid-1", "users", "uid-1", []byte("tenant1-data"), 60*time.Second)
	c.Set("tid-2", "users", "uid-1", []byte("tenant2-data"), 60*time.Second)

	val1, ok := c.Get("tid-1", "users", "uid-1")
	if !ok || string(val1) != "tenant1-data" {
		t.Errorf("tenant 1 data = %q, want tenant1-data", string(val1))
	}

	val2, ok := c.Get("tid-2", "users", "uid-1")
	if !ok || string(val2) != "tenant2-data" {
		t.Errorf("tenant 2 data = %q, want tenant2-data", string(val2))
	}
}

func TestHandleCacheInvalidation(t *testing.T) {
	c := NewCache(1024 * 1024)
	c.Set("tid-1", "users", "uid-1", []byte("data"), 60*time.Second)

	event := CacheInvalidationEvent{TenantID: "tid-1", Table: "users", ID: "uid-1"}
	data, err := msgpack.Marshal(event)
	if err != nil {
		t.Fatalf("Marshal error: %v", err)
	}

	msg := &gonats.Msg{Data: data}
	if err := c.HandleCacheInvalidation(context.Background(), msg); err != nil {
		t.Fatalf("HandleCacheInvalidation() error: %v", err)
	}

	_, ok := c.Get("tid-1", "users", "uid-1")
	if ok {
		t.Error("entry should be evicted after invalidation")
	}
}

func TestHandleCacheInvalidation_BadData(t *testing.T) {
	c := NewCache(1024 * 1024)
	msg := &gonats.Msg{Data: []byte("invalid")}
	err := c.HandleCacheInvalidation(context.Background(), msg)
	if err == nil {
		t.Error("expected error for invalid data")
	}
}

func TestCache_DefaultTTL(t *testing.T) {
	// Using zero TTL should fall back to default
	c := NewCache(1024 * 1024)
	err := c.Set("tid-1", "t", "1", []byte("d"), 0)
	if err != nil {
		t.Fatalf("Set() with zero TTL error: %v", err)
	}
	val, ok := c.Get("tid-1", "t", "1")
	if !ok {
		t.Error("Get() should succeed immediately after Set()")
	}
	if string(val) != "d" {
		t.Errorf("Get() = %q, want %q", string(val), "d")
	}
}

func TestCacheInvalidationEvent_MsgPackRoundTrip(t *testing.T) {
	event := CacheInvalidationEvent{TenantID: "tid-1", Table: "users", ID: "uid-1"}
	data, err := msgpack.Marshal(event)
	if err != nil {
		t.Fatalf("Marshal error: %v", err)
	}
	var decoded CacheInvalidationEvent
	if err := msgpack.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("Unmarshal error: %v", err)
	}
	if decoded.TenantID != "tid-1" || decoded.Table != "users" || decoded.ID != "uid-1" {
		t.Errorf("round-trip failed: %+v", decoded)
	}
}
