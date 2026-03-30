// Package cache provides L1 in-process cache using freecache for GET-by-ID lookups.
// Keys follow the format: {tenant_id}:{table}:{id}.
// Cache invalidation is triggered by DAL events via NATS.
// [traces-to: ALL]
package cache

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/coocood/freecache"
	gonats "github.com/nats-io/nats.go"
	"github.com/vmihailenco/msgpack/v5"
)

// DefaultTTL is the default time-to-live for cached entries.
const DefaultTTL = 60 * time.Second

// Cache wraps freecache with tenant-keyed operations.
type Cache struct {
	fc     *freecache.Cache
	logger *slog.Logger
}

// CacheOption is a functional option for NewCache.
type CacheOption func(*Cache)

// WithLogger sets a logger on the cache.
func WithLogger(logger *slog.Logger) CacheOption {
	return func(c *Cache) { c.logger = logger }
}

// NewCache creates a new L1 cache with the given size in bytes.
func NewCache(sizeBytes int, opts ...CacheOption) *Cache {
	c := &Cache{
		fc: freecache.NewCache(sizeBytes),
	}
	for _, o := range opts {
		o(c)
	}
	return c
}

// BuildKey builds a cache key from tenant, table, and entity ID.
// Format: {tenant_id}:{table}:{id}
func BuildKey(tenantID, table, id string) string {
	return fmt.Sprintf("%s:%s:%s", tenantID, table, id)
}

// Get retrieves a cached value by tenant, table, and ID.
// Returns the value and true if found, nil and false otherwise.
func (c *Cache) Get(tenantID, table, id string) ([]byte, bool) {
	key := []byte(BuildKey(tenantID, table, id))
	val, err := c.fc.Get(key)
	if err != nil {
		return nil, false
	}
	return val, true
}

// Set stores a value with TTL by tenant, table, and ID.
func (c *Cache) Set(tenantID, table, id string, value []byte, ttl time.Duration) error {
	key := []byte(BuildKey(tenantID, table, id))
	ttlSeconds := int(ttl.Seconds())
	if ttlSeconds < 1 {
		ttlSeconds = int(DefaultTTL.Seconds())
	}
	return c.fc.Set(key, value, ttlSeconds)
}

// Delete removes a cached value by tenant, table, and ID.
func (c *Cache) Delete(tenantID, table, id string) {
	key := []byte(BuildKey(tenantID, table, id))
	c.fc.Del(key)
}

// Clear flushes all entries from the cache.
func (c *Cache) Clear() {
	c.fc.Clear()
}

// EntryCount returns the number of entries in the cache.
func (c *Cache) EntryCount() int64 {
	return c.fc.EntryCount()
}

// CacheInvalidationEvent is the MsgPack payload from DAL cache invalidation events.
type CacheInvalidationEvent struct {
	TenantID string `msgpack:"tenant_id"`
	Table    string `msgpack:"table"`
	ID       string `msgpack:"id"`
}

// HandleCacheInvalidation is a JetStream handler for DAL cache invalidation events.
// Subscribe to: tenant.*.dal.cache.event.invalidated
func (c *Cache) HandleCacheInvalidation(_ context.Context, msg *gonats.Msg) error {
	var event CacheInvalidationEvent
	if err := msgpack.Unmarshal(msg.Data, &event); err != nil {
		if c.logger != nil {
			c.logger.Warn("cache invalidation decode error", slog.String("error", err.Error()))
		}
		return fmt.Errorf("cache invalidation decode: %w", err)
	}

	c.Delete(event.TenantID, event.Table, event.ID)

	if c.logger != nil {
		c.logger.Debug("cache invalidated",
			slog.String("tenant_id", event.TenantID),
			slog.String("table", event.Table),
			slog.String("id", event.ID),
		)
	}
	return nil
}
