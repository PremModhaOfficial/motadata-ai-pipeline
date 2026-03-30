// Package msgpack provides encoding and decoding helpers for MsgPack,
// the sole wire format for all inter-service communication.
// [traces-to: ALL]
package msgpack

import (
	"fmt"

	"github.com/vmihailenco/msgpack/v5"
)

// Encode marshals a value to MsgPack bytes.
func Encode(v interface{}) ([]byte, error) {
	data, err := msgpack.Marshal(v)
	if err != nil {
		return nil, fmt.Errorf("msgpack encode: %w", err)
	}
	return data, nil
}

// Decode unmarshals MsgPack bytes into a value.
func Decode(data []byte, v interface{}) error {
	if err := msgpack.Unmarshal(data, v); err != nil {
		return fmt.Errorf("msgpack decode: %w", err)
	}
	return nil
}

// PageMeta represents pagination metadata for list responses.
type PageMeta struct {
	Page       int `msgpack:"page"`
	PageSize   int `msgpack:"page_size"`
	Total      int `msgpack:"total"`
	TotalPages int `msgpack:"total_pages"`
}

// ColumnarResult represents a columnar-encoded query result from DAL.
type ColumnarResult struct {
	Columns []string        `msgpack:"columns"`
	Rows    [][]interface{} `msgpack:"rows"`
	Total   int             `msgpack:"total"`
	Meta    *PageMeta       `msgpack:"meta"`
}

// DecodeResult parses columnar MsgPack result bytes into a ColumnarResult.
func DecodeResult(data []byte) (*ColumnarResult, error) {
	var result ColumnarResult
	if err := Decode(data, &result); err != nil {
		return nil, fmt.Errorf("msgpack decode result: %w", err)
	}
	return &result, nil
}

// ParseRows converts a columnar result into a slice of maps.
func ParseRows(result *ColumnarResult) []map[string]interface{} {
	if result == nil || len(result.Columns) == 0 {
		return nil
	}
	rows := make([]map[string]interface{}, 0, len(result.Rows))
	for _, row := range result.Rows {
		m := make(map[string]interface{}, len(result.Columns))
		for i, col := range result.Columns {
			if i < len(row) {
				m[col] = row[i]
			}
		}
		rows = append(rows, m)
	}
	return rows
}
