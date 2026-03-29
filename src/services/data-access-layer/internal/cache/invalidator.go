// Package cache provides cache invalidation for DAL.
// [traces-to: ALL]
package cache

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/vmihailenco/msgpack/v5"

	natspkg "github.com/motadata/platform/pkg/nats"
)

// InvalidationEvent is the payload published on cache invalidation.
type InvalidationEvent struct {
	TenantID string `msgpack:"tenant_id"`
	Table    string `msgpack:"table"`
	ID       string `msgpack:"id"`
}

// Invalidator publishes cache invalidation events via JetStream
// and also deletes L2 entries.
type Invalidator struct {
	nc      *natspkg.Client
	l2Cache *DragonflyClient
}

// NewInvalidator creates a new cache Invalidator.
func NewInvalidator(nc *natspkg.Client, l2 ...*DragonflyClient) *Invalidator {
	inv := &Invalidator{nc: nc}
	if len(l2) > 0 {
		inv.l2Cache = l2[0]
	}
	return inv
}

// Invalidate removes the entry from L2 cache and publishes a cache
// invalidation event so entity services can clear their L1.
func (inv *Invalidator) Invalidate(ctx context.Context, tenantID, table, id string) error {
	// Delete from L2 cache — best effort, log on error but continue
	if inv.l2Cache != nil {
		key := BuildKey(tenantID, table, id)
		if err := inv.l2Cache.Delete(ctx, key); err != nil {
			slog.Warn("L2 cache invalidation failed",
				"tenant_id", tenantID,
				"table", table,
				"id", id,
				"error", err,
			)
		}
	}

	// Publish invalidation event via JetStream
	event := InvalidationEvent{
		TenantID: tenantID,
		Table:    table,
		ID:       id,
	}
	data, err := msgpack.Marshal(event)
	if err != nil {
		return fmt.Errorf("invalidator: marshal: %w", err)
	}

	subject := fmt.Sprintf("tenant.%s.dal.cache.event.invalidated", tenantID)
	natsEvent := &natspkg.NATSEvent{
		EventType: "dal.cache.invalidated",
		TenantID:  tenantID,
		Payload:   data,
	}
	_, err = inv.nc.PublishEvent(ctx, subject, natsEvent)
	if err != nil {
		return fmt.Errorf("invalidator: publish: %w", err)
	}
	return nil
}
