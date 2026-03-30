// Package parser provides MsgPack deserialization for DAL query requests.
// [traces-to: ALL]
package parser

import (
	"fmt"

	"github.com/vmihailenco/msgpack/v5"
)

// Parse deserializes MsgPack bytes into an internal QueryStruct.
func Parse(data []byte) (*QueryStruct, error) {
	var qs QueryStruct
	if err := msgpack.Unmarshal(data, &qs); err != nil {
		return nil, fmt.Errorf("parser: unmarshal QueryStruct: %w", err)
	}
	return &qs, nil
}

// ParseBatch deserializes MsgPack bytes into a slice of internal QueryStructs.
func ParseBatch(data []byte) ([]QueryStruct, error) {
	var ops []QueryStruct
	if err := msgpack.Unmarshal(data, &ops); err != nil {
		return nil, fmt.Errorf("parser: unmarshal batch: %w", err)
	}
	return ops, nil
}
