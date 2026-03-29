// Package encoding provides column-oriented MsgPack encoding for query results.
// [traces-to: ALL]
package encoding

import (
	"fmt"

	"github.com/vmihailenco/msgpack/v5"
)

// ColumnarResult is the DAL-internal column-oriented result structure.
// Data is stored per-column (map[column_name] → array of values) instead of per-row.
type ColumnarResult struct {
	Columns []string                   `msgpack:"columns"`
	Data    map[string][]interface{}   `msgpack:"data"`
	Total   int                        `msgpack:"total"`
}

// EncodeColumnar encodes rows and columns into column-oriented MsgPack bytes.
// Rows are transposed into per-column arrays for efficient columnar access.
func EncodeColumnar(columns []string, rows [][]interface{}, total int) ([]byte, error) {
	colData := make(map[string][]interface{}, len(columns))
	for _, col := range columns {
		colData[col] = make([]interface{}, 0, len(rows))
	}
	for _, row := range rows {
		for i, col := range columns {
			if i < len(row) {
				colData[col] = append(colData[col], row[i])
			} else {
				colData[col] = append(colData[col], nil)
			}
		}
	}
	result := &ColumnarResult{
		Columns: columns,
		Data:    colData,
		Total:   total,
	}
	data, err := msgpack.Marshal(result)
	if err != nil {
		return nil, fmt.Errorf("encoding: columnar marshal: %w", err)
	}
	return data, nil
}

// EncodeSingle encodes a single row result into MsgPack bytes.
func EncodeSingle(columns []string, row []interface{}) ([]byte, error) {
	if len(row) == 0 {
		return nil, fmt.Errorf("encoding: empty row")
	}
	return EncodeColumnar(columns, [][]interface{}{row}, 1)
}

// EncodeEmpty encodes an empty result with the given columns.
func EncodeEmpty(columns []string) ([]byte, error) {
	return EncodeColumnar(columns, [][]interface{}{}, 0)
}
