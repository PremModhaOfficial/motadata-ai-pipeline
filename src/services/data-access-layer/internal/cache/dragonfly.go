// Package cache provides L2 Dragonfly cache client for DAL.
// [traces-to: ALL]
package cache

import (
	"context"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

// DefaultL2TTL is the default TTL for L2 cache entries.
const DefaultL2TTL = 300 * time.Second

// DragonflyClient wraps a Redis-compatible client for L2 caching.
type DragonflyClient struct {
	client *redis.Client
}

// NewDragonflyClient creates a new Dragonfly cache client.
func NewDragonflyClient(addr string) *DragonflyClient {
	return &DragonflyClient{
		client: redis.NewClient(&redis.Options{Addr: addr}),
	}
}

// BuildKey builds a cache key: {tenant_id}:{table}:{id}.
func BuildKey(tenantID, table, id string) string {
	return fmt.Sprintf("%s:%s:%s", tenantID, table, id)
}

// Get retrieves a cached value from Dragonfly.
// Returns nil, nil if key does not exist (cache miss).
func (c *DragonflyClient) Get(ctx context.Context, key string) ([]byte, error) {
	val, err := c.client.Get(ctx, key).Bytes()
	if err == redis.Nil {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("dragonfly get: %w", err)
	}
	return val, nil
}

// Set stores a value in Dragonfly with TTL.
func (c *DragonflyClient) Set(ctx context.Context, key string, value []byte, ttl time.Duration) error {
	if ttl <= 0 {
		ttl = DefaultL2TTL
	}
	if err := c.client.Set(ctx, key, value, ttl).Err(); err != nil {
		return fmt.Errorf("dragonfly set: %w", err)
	}
	return nil
}

// Delete removes a cached value.
func (c *DragonflyClient) Delete(ctx context.Context, key string) error {
	if err := c.client.Del(ctx, key).Err(); err != nil {
		return fmt.Errorf("dragonfly delete: %w", err)
	}
	return nil
}

// Close closes the Dragonfly client.
func (c *DragonflyClient) Close() error {
	return c.client.Close()
}
