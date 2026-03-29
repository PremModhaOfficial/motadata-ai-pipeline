// Package executor provides DuckDB analytics query execution.
// [traces-to: ALL]
package executor

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
)

// AnalyticsExecutor runs analytics queries via pg_duckdb.
type AnalyticsExecutor struct{}

// NewAnalyticsExecutor creates a new AnalyticsExecutor.
func NewAnalyticsExecutor() *AnalyticsExecutor {
	return &AnalyticsExecutor{}
}

// Execute runs an analytics query with force_duckdb_execution enabled.
// It sets force_duckdb_execution=true before executing the query.
func (e *AnalyticsExecutor) Execute(ctx context.Context, conn *pgxpool.Conn, sql string, args ...interface{}) ([][]interface{}, []string, error) {
	// Enable DuckDB execution for this query
	_, err := conn.Exec(ctx, "SET force_duckdb_execution = true")
	if err != nil {
		return nil, nil, fmt.Errorf("analytics: set duckdb execution: %w", err)
	}
	// Always reset DuckDB mode, even on error, to avoid polluting pooled connections.
	defer func() {
		_, _ = conn.Exec(ctx, "SET force_duckdb_execution = false")
	}()

	rows, err := conn.Query(ctx, sql, args...)
	if err != nil {
		return nil, nil, fmt.Errorf("analytics execute: %w", err)
	}
	defer rows.Close()

	fds := rows.FieldDescriptions()
	columns := make([]string, len(fds))
	for i, fd := range fds {
		columns[i] = fd.Name
	}

	var result [][]interface{}
	for rows.Next() {
		vals, scanErr := rows.Values()
		if scanErr != nil {
			return nil, nil, fmt.Errorf("analytics scan: %w", scanErr)
		}
		row := make([]interface{}, len(vals))
		copy(row, vals)
		result = append(result, row)
	}
	if err := rows.Err(); err != nil {
		return nil, nil, fmt.Errorf("analytics rows: %w", err)
	}

	return result, columns, nil
}
