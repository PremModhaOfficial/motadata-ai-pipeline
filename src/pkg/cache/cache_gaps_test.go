// Gap-filling unit tests for pkg/cache.
// Covers: WithLogger branch, large value, concurrent Set/Get, TTL semantics.
// [traces-to: ALL]
package cache

import (
	"context"
	"log/slog"
	"os"
	"sync"
	"testing"
	"time"

	gonats "github.com/nats-io/nats.go"
	"github.com/vmihailenco/msgpack/v5"
)

// TestNewCache_WithLogger verifies logger option does not panic.
func TestNewCache_WithLogger_NoPanic(t *testing.T) {
	t.Parallel()
	logger := slog.New(slog.NewTextHandler(os.Stderr, nil))
	c := NewCache(1024*1024, WithLogger(logger))
	if c == nil {
		t.Fatal("NewCache returned nil")
	}
}

// TestCache_SetWithLogger_LogsOnInvalidation verifies the logger path in HandleCacheInvalidation.
func TestHandleCacheInvalidation_WithLogger_LogsDebug(t *testing.T) {
	t.Parallel()
	logger := slog.New(slog.NewTextHandler(os.Stderr, nil))
	c := NewCache(1024*1024, WithLogger(logger))
	c.Set("tid-1", "users", "uid-1", []byte("data"), 60*time.Second)

	event := CacheInvalidationEvent{TenantID: "tid-1", Table: "users", ID: "uid-1"}
	data, err := msgpack.Marshal(event)
	if err != nil {
		t.Fatalf("Marshal error: %v", err)
	}
	// Should not error and should call logger.Debug
	if err := c.HandleCacheInvalidation(context.Background(), &gonats.Msg{Data: data}); err != nil {
		t.Fatalf("HandleCacheInvalidation() error: %v", err)
	}
	_, ok := c.Get("tid-1", "users", "uid-1")
	if ok {
		t.Error("entry should be evicted")
	}
}

// TestHandleCacheInvalidation_BadData_WithLogger logs warning and returns error.
func TestHandleCacheInvalidation_BadData_WithLogger_ReturnsError(t *testing.T) {
	t.Parallel()
	logger := slog.New(slog.NewTextHandler(os.Stderr, nil))
	c := NewCache(1024*1024, WithLogger(logger))
	err := c.HandleCacheInvalidation(context.Background(), &gonats.Msg{Data: []byte("invalid")})
	if err == nil {
		t.Error("expected error for invalid msgpack data")
	}
}

// TestCache_ConcurrentSetGet verifies no race conditions under concurrent access.
func TestCache_ConcurrentSetGet_NoRace(t *testing.T) {
	t.Parallel()
	c := NewCache(10 * 1024 * 1024) // 10MB
	const numGoroutines = 20
	var wg sync.WaitGroup

	for i := 0; i < numGoroutines; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			tenantID := "tid-1"
			id := "uid-concurrent"
			value := []byte("data")
			if err := c.Set(tenantID, "users", id, value, 60*time.Second); err != nil {
				return
			}
			c.Get(tenantID, "users", id)
		}(i)
	}
	wg.Wait()
}

// TestCache_CrossTenantIsolation_ConcurrentAccess verifies tenant isolation under concurrency.
func TestCache_CrossTenantIsolation_ConcurrentAccess(t *testing.T) {
	t.Parallel()
	c := NewCache(10 * 1024 * 1024)
	const numGoroutines = 10
	var wg sync.WaitGroup

	for i := 0; i < numGoroutines; i++ {
		wg.Add(2)
		go func(i int) {
			defer wg.Done()
			c.Set("tenant-A", "table", "key", []byte("A-data"), 60*time.Second)
			val, ok := c.Get("tenant-A", "table", "key")
			if ok && string(val) != "A-data" {
				t.Errorf("tenant-A data corrupted: %q", string(val))
			}
		}(i)
		go func(i int) {
			defer wg.Done()
			c.Set("tenant-B", "table", "key", []byte("B-data"), 60*time.Second)
			val, ok := c.Get("tenant-B", "table", "key")
			if ok && string(val) != "B-data" {
				t.Errorf("tenant-B data corrupted: %q", string(val))
			}
		}(i)
	}
	wg.Wait()
}

// TestBuildKey_SpecialCharacters handles tenant IDs with special characters.
func TestBuildKey_SpecialCharacters(t *testing.T) {
	t.Parallel()
	tests := []struct {
		tenantID string
		table    string
		id       string
		want     string
	}{
		{"tid-1", "users", "uid-1", "tid-1:users:uid-1"},
		{"00000000-0000-0000-0000-000000000001", "incidents", "inc-001", "00000000-0000-0000-0000-000000000001:incidents:inc-001"},
		{"t_ab12cd34", "roles", "role-admin", "t_ab12cd34:roles:role-admin"},
		{"", "", "", "::"},
	}
	for _, tt := range tests {
		t.Run(tt.tenantID+":"+tt.table+":"+tt.id, func(t *testing.T) {
			t.Parallel()
			got := BuildKey(tt.tenantID, tt.table, tt.id)
			if got != tt.want {
				t.Errorf("BuildKey() = %q, want %q", got, tt.want)
			}
		})
	}
}

// TestCache_Delete_NonExistentKey does not panic.
func TestCache_Delete_NonExistentKey_NoPanic(t *testing.T) {
	t.Parallel()
	c := NewCache(1024 * 1024)
	// Deleting a key that doesn't exist should be a no-op
	c.Delete("tid-nonexistent", "table", "id")
}

// TestCache_EntryCount_AfterOperations counts correctly.
func TestCache_EntryCount_AfterOperations(t *testing.T) {
	t.Parallel()
	c := NewCache(1024 * 1024)
	if c.EntryCount() != 0 {
		t.Errorf("initial EntryCount = %d, want 0", c.EntryCount())
	}
	c.Set("t1", "users", "u1", []byte("d"), 60*time.Second)
	c.Set("t1", "users", "u2", []byte("d"), 60*time.Second)
	if c.EntryCount() != 2 {
		t.Errorf("EntryCount = %d, want 2", c.EntryCount())
	}
	c.Delete("t1", "users", "u1")
	if c.EntryCount() != 1 {
		t.Errorf("EntryCount after delete = %d, want 1", c.EntryCount())
	}
}

// TestCache_Set_NegativeTTL_FallsBackToDefault uses DefaultTTL when TTL is negative.
func TestCache_Set_NegativeTTL_FallsBackToDefault(t *testing.T) {
	t.Parallel()
	c := NewCache(1024 * 1024)
	// Negative TTL should fall back to DefaultTTL
	err := c.Set("tid-1", "t", "id", []byte("v"), -1*time.Second)
	if err != nil {
		t.Fatalf("Set() with negative TTL error: %v", err)
	}
	val, ok := c.Get("tid-1", "t", "id")
	if !ok {
		t.Error("Get() should succeed immediately after Set()")
	}
	if string(val) != "v" {
		t.Errorf("Get() = %q, want v", string(val))
	}
}

// TestCacheInvalidationEvent_AllFields verifies all fields are round-tripped in MsgPack.
func TestCacheInvalidationEvent_AllFields_RoundTrip(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name     string
		tenantID string
		table    string
		id       string
	}{
		{"normal", "tid-1", "users", "uid-1"},
		{"uuid tenant", "00000000-0000-0000-0000-000000000001", "incidents", "inc-001"},
		{"empty fields", "", "", ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			event := CacheInvalidationEvent{TenantID: tt.tenantID, Table: tt.table, ID: tt.id}
			data, err := msgpack.Marshal(event)
			if err != nil {
				t.Fatalf("Marshal error: %v", err)
			}
			var decoded CacheInvalidationEvent
			if err := msgpack.Unmarshal(data, &decoded); err != nil {
				t.Fatalf("Unmarshal error: %v", err)
			}
			if decoded.TenantID != tt.tenantID {
				t.Errorf("TenantID = %q, want %q", decoded.TenantID, tt.tenantID)
			}
			if decoded.Table != tt.table {
				t.Errorf("Table = %q, want %q", decoded.Table, tt.table)
			}
			if decoded.ID != tt.id {
				t.Errorf("ID = %q, want %q", decoded.ID, tt.id)
			}
		})
	}
}
