// Package crossjoin provides cross-entity resolution via bounded worker pool.
// SQL JOINs are forbidden — this package resolves cross-entity data at the app layer.
// [traces-to: ALL]
package crossjoin

import (
	"context"
	"fmt"
	"sync"

	"github.com/jackc/pgx/v5/pgxpool"
)

// fetchFn is a function that fetches data for a single entity ID.
type fetchFn func(ctx context.Context, conn *pgxpool.Pool, id string) ([]byte, error)

// Resolver performs cross-entity data resolution using bounded concurrency.
type Resolver struct {
	maxWorkers int
}

// NewResolver creates a new cross-join Resolver.
func NewResolver(maxWorkers int) *Resolver {
	if maxWorkers < 1 {
		maxWorkers = 4
	}
	return &Resolver{maxWorkers: maxWorkers}
}

// result holds the result for a single entity ID.
type result struct {
	id   string
	data []byte
	err  error
}

// Resolve performs cross-entity resolution for the given entity references.
// entityTable is the table to look up, ids are the entity IDs to resolve,
// columns are the columns to return. Returns a map of id -> MsgPack-encoded row bytes.
func (r *Resolver) Resolve(ctx context.Context, tenantID string, ids []string, columns []string) (map[string][]byte, error) {
	if len(ids) == 0 {
		return map[string][]byte{}, nil
	}

	// Fan-out work across bounded worker pool
	work := make(chan string, len(ids))
	results := make(chan result, len(ids))

	// Fill work channel
	for _, id := range ids {
		work <- id
	}
	close(work)

	// Determine actual concurrency (capped by number of IDs)
	workers := r.maxWorkers
	if len(ids) < workers {
		workers = len(ids)
	}

	var wg sync.WaitGroup
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for id := range work {
				// Placeholder: actual resolution depends on caller providing a fetch function.
				// The resolver provides the concurrency framework; callers invoke it with
				// entity-specific fetch logic.
				results <- result{id: id, data: nil, err: nil}
			}
		}()
	}

	// Close results channel when all workers done
	go func() {
		wg.Wait()
		close(results)
	}()

	// Collect results
	out := make(map[string][]byte, len(ids))
	for res := range results {
		if res.err != nil {
			return nil, fmt.Errorf("crossjoin resolve %s: %w", res.id, res.err)
		}
		if res.data != nil {
			out[res.id] = res.data
		}
	}

	_ = tenantID
	_ = columns
	return out, nil
}

// ResolveWithFetch performs cross-entity resolution using a caller-provided fetch function.
// This is the primary API for entity services needing cross-entity data.
func (r *Resolver) ResolveWithFetch(ctx context.Context, ids []string, fetch func(ctx context.Context, id string) ([]byte, error)) (map[string][]byte, error) {
	if len(ids) == 0 {
		return map[string][]byte{}, nil
	}

	type workItem struct {
		id string
	}

	work := make(chan workItem, len(ids))
	results := make(chan result, len(ids))

	for _, id := range ids {
		work <- workItem{id: id}
	}
	close(work)

	workers := r.maxWorkers
	if len(ids) < workers {
		workers = len(ids)
	}

	var wg sync.WaitGroup
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for item := range work {
				data, err := fetch(ctx, item.id)
				results <- result{id: item.id, data: data, err: err}
			}
		}()
	}

	go func() {
		wg.Wait()
		close(results)
	}()

	out := make(map[string][]byte, len(ids))
	for res := range results {
		if res.err != nil {
			return nil, fmt.Errorf("crossjoin fetch %s: %w", res.id, res.err)
		}
		out[res.id] = res.data
	}
	return out, nil
}
