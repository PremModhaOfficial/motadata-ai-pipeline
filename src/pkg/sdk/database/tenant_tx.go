// [traces-to: sdk]
package database

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/motadata/platform/pkg/sdk/tenant"
)

// WithTenant executes a function within a tenant-scoped transaction.
// It opens a transaction, sets the search_path to the tenant schema using SET LOCAL,
// calls the provided function, and commits or rolls back based on the returned error.
func WithTenant(ctx context.Context, pool *pgxpool.Pool, schemaName string, fn func(ctx context.Context, tx pgx.Tx) error) error {
	tx, err := pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin transaction: %w", err)
	}

	// SET LOCAL search_path is transaction-scoped.
	if err := tenant.SetSearchPath(ctx, &pgxTxAdapter{tx}, schemaName); err != nil {
		_ = tx.Rollback(ctx)
		return fmt.Errorf("set search path: %w", err)
	}

	if err := fn(ctx, tx); err != nil {
		_ = tx.Rollback(ctx)
		return err
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit transaction: %w", err)
	}

	return nil
}

// WithMgmt executes a function within a transaction scoped to the _mgmt schema.
func WithMgmt(ctx context.Context, pool *pgxpool.Pool, fn func(ctx context.Context, tx pgx.Tx) error) error {
	return WithTenant(ctx, pool, "_mgmt", fn)
}

// pgxTxAdapter adapts pgx.Tx to tenant.TxExecutor interface.
type pgxTxAdapter struct {
	tx pgx.Tx
}

func (a *pgxTxAdapter) Exec(ctx context.Context, sql string, args ...any) (any, error) {
	return a.tx.Exec(ctx, sql, args...)
}
