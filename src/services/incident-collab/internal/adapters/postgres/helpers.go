// Package postgres provides shared helpers for PostgreSQL repository adapters.
// [traces-to: US-INC-04.1.01]
package postgres

import (
	"encoding/json"
	"fmt"

	"github.com/jackc/pgx/v5"
)

// scanToMapSlice scans all rows into a slice of maps for generic result encoding.
func scanToMapSlice(rows pgx.Rows) ([]map[string]any, error) {
	fieldDescs := rows.FieldDescriptions()
	var result []map[string]any

	for rows.Next() {
		values, err := rows.Values()
		if err != nil {
			return nil, fmt.Errorf("scan row values: %w", err)
		}
		row := make(map[string]any, len(fieldDescs))
		for i, fd := range fieldDescs {
			row[fd.Name] = values[i]
		}
		result = append(result, row)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate rows: %w", err)
	}
	return result, nil
}

// marshalResult encodes a result slice to JSON bytes.
func marshalResult(result []map[string]any) ([]byte, error) {
	if result == nil {
		result = []map[string]any{}
	}
	data, err := json.Marshal(result)
	if err != nil {
		return nil, fmt.Errorf("marshal result: %w", err)
	}
	return data, nil
}
