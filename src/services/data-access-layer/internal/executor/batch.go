// Package executor provides batch transaction execution.
// [traces-to: ALL]
package executor

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
)

// BatchExecutor runs multiple queries in a single PostgreSQL transaction.
type BatchExecutor struct{}

// NewBatchExecutor creates a new BatchExecutor.
func NewBatchExecutor() *BatchExecutor {
	return &BatchExecutor{}
}

// BatchOp represents a single operation in a batch.
type BatchOp struct {
	SQL  string
	Args []interface{}
}

// Execute runs a batch of SQL statements within a single transaction.
// Each statement is executed sequentially; all succeed or all roll back.
func (e *BatchExecutor) Execute(ctx context.Context, conn *pgxpool.Conn, ops []BatchOp) ([][][]interface{}, [][]string, error) {
	tx, err := conn.Begin(ctx)
	if err != nil {
		return nil, nil, fmt.Errorf("batch: begin tx: %w", err)
	}
	defer tx.Rollback(ctx) //nolint:errcheck

	allRows := make([][][]interface{}, 0, len(ops))
	allCols := make([][]string, 0, len(ops))

	for i, op := range ops {
		rows, queryErr := tx.Query(ctx, op.SQL, op.Args...)
		if queryErr != nil {
			return nil, nil, fmt.Errorf("batch[%d]: %w", i, queryErr)
		}

		fds := rows.FieldDescriptions()
		columns := make([]string, len(fds))
		for j, fd := range fds {
			columns[j] = fd.Name
		}

		var opRows [][]interface{}
		for rows.Next() {
			vals, scanErr := rows.Values()
			if scanErr != nil {
				rows.Close()
				return nil, nil, fmt.Errorf("batch[%d] scan: %w", i, scanErr)
			}
			row := make([]interface{}, len(vals))
			copy(row, vals)
			opRows = append(opRows, row)
		}
		rows.Close()
		if rows.Err() != nil {
			return nil, nil, fmt.Errorf("batch[%d] rows: %w", i, rows.Err())
		}

		allRows = append(allRows, opRows)
		allCols = append(allCols, columns)
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, nil, fmt.Errorf("batch: commit: %w", err)
	}
	return allRows, allCols, nil
}
