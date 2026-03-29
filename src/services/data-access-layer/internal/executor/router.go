// Package executor routes compiled queries to OLTP or DuckDB engines.
// [traces-to: ALL]
package executor

import (
	"context"
	"fmt"

	"github.com/motadata/platform/services/data-access-layer/internal/compiler"
	"github.com/motadata/platform/services/data-access-layer/internal/pool"
)

// Router dispatches compiled queries to the appropriate executor.
type Router struct {
	poolMgr   *pool.Manager
	oltp      *OLTPExecutor
	analytics *AnalyticsExecutor
	batch     *BatchExecutor
}

// NewRouter creates a new query Router.
func NewRouter(poolMgr *pool.Manager) *Router {
	return &Router{
		poolMgr:   poolMgr,
		oltp:      NewOLTPExecutor(),
		analytics: NewAnalyticsExecutor(),
		batch:     NewBatchExecutor(),
	}
}

// Execute routes a compiled query to the appropriate engine and returns raw rows.
// appDB is the application database name, tenantID is used for schema routing.
func (r *Router) Execute(ctx context.Context, appDB, tenantID string, cq *compiler.CompiledQuery) ([][]interface{}, []string, error) {
	conn, err := r.poolMgr.AcquireForTenant(ctx, appDB, tenantID)
	if err != nil {
		return nil, nil, fmt.Errorf("router: acquire: %w", err)
	}
	defer conn.Release()

	if cq.IsDuckDB {
		return r.analytics.Execute(ctx, conn, cq.SQL, cq.Args...)
	}
	return r.oltp.Execute(ctx, conn, cq.SQL, cq.Args...)
}

// ExecuteBatch executes multiple queries in a single transaction.
func (r *Router) ExecuteBatch(ctx context.Context, appDB, tenantID string, cqs []*compiler.CompiledQuery) ([][][]interface{}, [][]string, error) {
	conn, err := r.poolMgr.AcquireForTenant(ctx, appDB, tenantID)
	if err != nil {
		return nil, nil, fmt.Errorf("router: acquire for batch: %w", err)
	}
	defer conn.Release()

	ops := make([]BatchOp, len(cqs))
	for i, cq := range cqs {
		ops[i] = BatchOp{SQL: cq.SQL, Args: cq.Args}
	}

	return r.batch.Execute(ctx, conn, ops)
}
