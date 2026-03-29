// Package executor provides OLTP query execution via pgx.
// [traces-to: ALL]
package executor

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
)

// OLTPExecutor runs standard OLTP queries against PostgreSQL.
type OLTPExecutor struct{}

// NewOLTPExecutor creates a new OLTPExecutor.
func NewOLTPExecutor() *OLTPExecutor {
	return &OLTPExecutor{}
}

// Execute runs a parameterized SQL query and returns rows as generic slices.
// Returns (rows, columns, error). Each row is []interface{}.
func (e *OLTPExecutor) Execute(ctx context.Context, conn *pgxpool.Conn, sql string, args ...interface{}) ([][]interface{}, []string, error) {
	rows, err := conn.Query(ctx, sql, args...)
	if err != nil {
		return nil, nil, fmt.Errorf("oltp execute: %w", err)
	}
	defer rows.Close()

	// Get column names from field descriptions
	fds := rows.FieldDescriptions()
	columns := make([]string, len(fds))
	for i, fd := range fds {
		columns[i] = fd.Name
	}

	var result [][]interface{}
	for rows.Next() {
		vals, scanErr := rows.Values()
		if scanErr != nil {
			return nil, nil, fmt.Errorf("oltp scan: %w", scanErr)
		}
		row := make([]interface{}, len(vals))
		copy(row, vals)
		result = append(result, row)
	}
	if err := rows.Err(); err != nil {
		return nil, nil, fmt.Errorf("oltp rows: %w", err)
	}

	return result, columns, nil
}
