// Package cache provides an L1 freecache wrapper for tenant-scoped GET-by-ID caching.
// [traces-to: SDK]
package cache

import (
	"context"
	"fmt"

	"github.com/coocood/freecache"
)

// L1Cache wraps freecache for tenant-scoped GET-by-ID caching.
type L1Cache struct {
	cache *freecache.Cache
	ttl   int // seconds
}

// Option configures the L1Cache.
type Option func(*L1Cache)

// WithTTL sets the cache TTL in seconds.
func WithTTL(seconds int) Option {
	return func(c *L1Cache) {
		c.ttl = seconds
	}
}

// NewL1Cache creates a new L1 cache with the given size in bytes.
func NewL1Cache(sizeBytes int, opts ...Option) *L1Cache {
	c := &L1Cache{
		cache: freecache.NewCache(sizeBytes),
		ttl:   60, // default 60 seconds
	}
	for _, opt := range opts {
		opt(c)
	}
	return c
}

// Key builds a cache key in the format {tenant_id}:{table}:{id}.
func Key(tenantID, table, id string) []byte {
	return []byte(fmt.Sprintf("%s:%s:%s", tenantID, table, id))
}

// Get retrieves a cached value. Returns nil, nil if not found.
func (c *L1Cache) Get(_ context.Context, tenantID, table, id string) ([]byte, error) {
	data, err := c.cache.Get(Key(tenantID, table, id))
	if err != nil {
		if err == freecache.ErrNotFound {
			return nil, nil
		}
		return nil, fmt.Errorf("cache get: %w", err)
	}
	return data, nil
}

// Set stores a value with the configured TTL.
func (c *L1Cache) Set(_ context.Context, tenantID, table, id string, data []byte) error {
	err := c.cache.Set(Key(tenantID, table, id), data, c.ttl)
	if err != nil {
		return fmt.Errorf("cache set: %w", err)
	}
	return nil
}

// Invalidate removes a cached entry.
func (c *L1Cache) Invalidate(_ context.Context, tenantID, table, id string) error {
	c.cache.Del(Key(tenantID, table, id))
	return nil
}

// InvalidateTable removes all entries for a table in a tenant.
// Note: freecache does not support prefix deletion, so this clears the entire cache.
// In practice, this is acceptable for L1 (small, per-replica, short TTL).
func (c *L1Cache) InvalidateTable(_ context.Context, _, _ string) error {
	c.cache.Clear()
	return nil
}

// EntryCount returns the number of entries in the cache.
func (c *L1Cache) EntryCount() int64 {
	return c.cache.EntryCount()
}
