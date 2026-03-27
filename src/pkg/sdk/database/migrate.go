// [traces-to: sdk]
package database

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/jackc/pgx/v5/pgxpool"
)

// MigrateAllTenants runs migrations for all active tenants found in _mgmt.tenants.
// It queries the management schema for active tenant schemas and applies
// the provided migration function to each.
func MigrateAllTenants(ctx context.Context, pool *pgxpool.Pool, migrateFn func(ctx context.Context, pool *pgxpool.Pool, schema string) error) error {
	rows, err := pool.Query(ctx, "SELECT schema_name FROM _mgmt.tenants WHERE is_active = true")
	if err != nil {
		return fmt.Errorf("query active tenants: %w", err)
	}
	defer rows.Close()

	var schemas []string
	for rows.Next() {
		var schema string
		if err := rows.Scan(&schema); err != nil {
			return fmt.Errorf("scan tenant schema: %w", err)
		}
		schemas = append(schemas, schema)
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("iterate tenant schemas: %w", err)
	}

	slog.Info("migrating tenants", "count", len(schemas))

	for _, schema := range schemas {
		slog.Info("migrating tenant schema", "schema", schema)
		if err := migrateFn(ctx, pool, schema); err != nil {
			return fmt.Errorf("migrate schema %s: %w", schema, err)
		}
	}

	return nil
}
