// Package cache provides typed NATS KV Store wrappers for caching.
// KV Store is an optional utility, NOT used for inter-service communication.
// [traces-to: sdk]
package cache

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	sdkerrors "github.com/motadata/platform/pkg/sdk/errors"
	"github.com/nats-io/nats.go/jetstream"
)

// KVCache provides typed get/put operations backed by NATS KV Store.
type KVCache[T any] struct {
	kv  jetstream.KeyValue
	ttl time.Duration
}

// NewKVCache creates or binds to a NATS KV bucket.
// Buckets are typically named: incident-config-cache, incident-sla-cache.
func NewKVCache[T any](ctx context.Context, js jetstream.JetStream, bucket string, ttl time.Duration) (*KVCache[T], error) {
	kv, err := js.CreateOrUpdateKeyValue(ctx, jetstream.KeyValueConfig{
		Bucket: bucket,
		TTL:    ttl,
	})
	if err != nil {
		return nil, fmt.Errorf("create/bind KV bucket %s: %w", bucket, err)
	}

	return &KVCache[T]{kv: kv, ttl: ttl}, nil
}

// Get retrieves a value by key. Returns ErrNotFound if absent or expired.
func (c *KVCache[T]) Get(ctx context.Context, key string) (T, error) {
	var zero T
	entry, err := c.kv.Get(ctx, key)
	if err != nil {
		return zero, sdkerrors.Wrap(sdkerrors.ErrNotFound, "CACHE_MISS",
			fmt.Sprintf("key %s not found in cache", key))
	}

	var val T
	if err := json.Unmarshal(entry.Value(), &val); err != nil {
		return zero, fmt.Errorf("unmarshal cached value for %s: %w", key, err)
	}

	return val, nil
}

// Put stores a value with the configured TTL.
func (c *KVCache[T]) Put(ctx context.Context, key string, value T) error {
	data, err := json.Marshal(value)
	if err != nil {
		return fmt.Errorf("marshal value for cache key %s: %w", key, err)
	}

	_, err = c.kv.Put(ctx, key, data)
	if err != nil {
		return fmt.Errorf("put cache key %s: %w", key, err)
	}

	return nil
}

// Delete removes a key (used for cache invalidation).
func (c *KVCache[T]) Delete(ctx context.Context, key string) error {
	if err := c.kv.Delete(ctx, key); err != nil {
		return fmt.Errorf("delete cache key %s: %w", key, err)
	}
	return nil
}
