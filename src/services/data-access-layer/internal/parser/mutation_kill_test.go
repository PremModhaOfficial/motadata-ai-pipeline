// Package parser — mutation-kill tests for MsgPack QueryStruct deserialization.
// [traces-to: ALL]
package parser

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/vmihailenco/msgpack/v5"
)

// ---------------------------------------------------------------------------
// Parse round-trip field precision mutations
// ---------------------------------------------------------------------------

// TestParse_MutationKill_LimitOffsetPreservedExactly verifies numeric fields survive round-trip.
// Kills: mutant that changes Limit/Offset field tag to alter mapping.
func TestParse_MutationKill_LimitOffsetPreservedExactly(t *testing.T) {
	t.Parallel()
	qs := QueryStruct{Limit: 1, Offset: 0}
	data, err := msgpack.Marshal(qs)
	require.NoError(t, err)
	result, err := Parse(data)
	require.NoError(t, err)
	assert.Equal(t, 1, result.Limit, "Limit=1 must survive round-trip exactly")
	assert.Equal(t, 0, result.Offset, "Offset=0 must survive round-trip as 0")

	qs2 := QueryStruct{Limit: 1000, Offset: 999}
	data2, _ := msgpack.Marshal(qs2)
	result2, _ := Parse(data2)
	assert.Equal(t, 1000, result2.Limit)
	assert.Equal(t, 999, result2.Offset)
}

// TestParse_MutationKill_ForceDuckDBBoolPreserved verifies boolean field survives.
// Kills: mutant that inverts ForceDuckDB on deserialization.
func TestParse_MutationKill_ForceDuckDBBoolPreserved(t *testing.T) {
	t.Parallel()
	tests := []struct{ val bool }{
		{true},
		{false},
	}
	for _, tt := range tests {
		tt := tt
		t.Run("ForceDuckDB", func(t *testing.T) {
			t.Parallel()
			qs := QueryStruct{Operation: "select", Table: "t", ForceDuckDB: tt.val}
			data, err := msgpack.Marshal(qs)
			require.NoError(t, err)
			result, err := Parse(data)
			require.NoError(t, err)
			assert.Equal(t, tt.val, result.ForceDuckDB,
				"ForceDuckDB must survive serialization as %v", tt.val)
		})
	}
}

// TestParse_MutationKill_FilterOperatorPreserved verifies filter fields survive exactly.
// Kills: mutant swapping Operator and Field in tag mapping.
func TestParse_MutationKill_FilterOperatorPreserved(t *testing.T) {
	t.Parallel()
	qs := QueryStruct{
		Operation: "select",
		Table:     "t",
		Filters: []Filter{
			{Field: "my_field", Operator: "gte", Value: 42},
		},
	}
	data, err := msgpack.Marshal(qs)
	require.NoError(t, err)
	result, err := Parse(data)
	require.NoError(t, err)
	require.Len(t, result.Filters, 1)
	assert.Equal(t, "my_field", result.Filters[0].Field,
		"Filter.Field must survive round-trip")
	assert.Equal(t, "gte", result.Filters[0].Operator,
		"Filter.Operator must survive round-trip")
}

// TestParse_MutationKill_EmptyBytes kills remove-error-return mutant.
func TestParse_MutationKill_EmptyBytes(t *testing.T) {
	t.Parallel()
	_, err := Parse([]byte{})
	assert.Error(t, err, "empty byte slice must return an error")
}

// TestParse_MutationKill_NilBytes kills nil-input handling.
func TestParse_MutationKill_NilBytes(t *testing.T) {
	t.Parallel()
	_, err := Parse(nil)
	assert.Error(t, err, "nil bytes must return an error")
}

// ---------------------------------------------------------------------------
// ParseBatch mutations
// ---------------------------------------------------------------------------

// TestParseBatch_MutationKill_EmptySlice kills nil-vs-empty slice mutant.
func TestParseBatch_MutationKill_EmptySlice(t *testing.T) {
	t.Parallel()
	empty := []QueryStruct{}
	data, err := msgpack.Marshal(empty)
	require.NoError(t, err)
	result, err := ParseBatch(data)
	require.NoError(t, err)
	assert.NotNil(t, result, "ParseBatch of empty slice must return non-nil slice")
	assert.Len(t, result, 0, "ParseBatch of empty slice must return empty slice")
}

// TestParseBatch_MutationKill_OrderPreserved kills index-swap mutant.
func TestParseBatch_MutationKill_OrderPreserved(t *testing.T) {
	t.Parallel()
	ops := []QueryStruct{
		{Operation: "insert", Table: "first"},
		{Operation: "update", Table: "second"},
		{Operation: "delete", Table: "third"},
	}
	data, err := msgpack.Marshal(ops)
	require.NoError(t, err)
	result, err := ParseBatch(data)
	require.NoError(t, err)
	require.Len(t, result, 3)
	assert.Equal(t, "first", result[0].Table, "first item must remain first")
	assert.Equal(t, "second", result[1].Table, "second item must remain second")
	assert.Equal(t, "third", result[2].Table, "third item must remain third")
	assert.Equal(t, "insert", result[0].Operation)
	assert.Equal(t, "update", result[1].Operation)
	assert.Equal(t, "delete", result[2].Operation)
}

// TestParse_MutationKill_DataMapPreserved verifies map key/value round-trip.
// Kills: mutant that inverts or drops map entries.
func TestParse_MutationKill_DataMapPreserved(t *testing.T) {
	t.Parallel()
	qs := QueryStruct{
		Operation: "insert",
		Table:     "users",
		Data: map[string]interface{}{
			"id":     "user-99",
			"email":  "x@y.z",
			"active": true,
		},
	}
	data, err := msgpack.Marshal(qs)
	require.NoError(t, err)
	result, err := Parse(data)
	require.NoError(t, err)
	assert.Equal(t, "user-99", result.Data["id"])
	assert.Equal(t, "x@y.z", result.Data["email"])
	assert.Equal(t, true, result.Data["active"])
}

// TestParse_MutationKill_AggregateFieldsPreserved verifies aggregate fields survive.
// Kills: mutant swapping Function/Field/Alias tags.
func TestParse_MutationKill_AggregateFieldsPreserved(t *testing.T) {
	t.Parallel()
	qs := QueryStruct{
		Operation: "aggregate",
		Table:     "t",
		Aggregates: []Aggregate{
			{Function: "sum", Field: "amount", Alias: "total_amount"},
		},
	}
	data, err := msgpack.Marshal(qs)
	require.NoError(t, err)
	result, err := Parse(data)
	require.NoError(t, err)
	require.Len(t, result.Aggregates, 1)
	assert.Equal(t, "sum", result.Aggregates[0].Function)
	assert.Equal(t, "amount", result.Aggregates[0].Field)
	assert.Equal(t, "total_amount", result.Aggregates[0].Alias)
}

// TestParse_MutationKill_OrderByDescPreserved verifies OrderBy.Desc survives round-trip.
// Kills: mutant inverting OrderBy.Desc bool on deserialization.
func TestParse_MutationKill_OrderByDescPreserved(t *testing.T) {
	t.Parallel()
	qs := QueryStruct{
		Operation: "select",
		Table:     "t",
		OrderBy:   []OrderBy{{Field: "created_at", Desc: true}},
		Limit:     10,
	}
	data, err := msgpack.Marshal(qs)
	require.NoError(t, err)
	result, err := Parse(data)
	require.NoError(t, err)
	require.Len(t, result.OrderBy, 1)
	assert.True(t, result.OrderBy[0].Desc, "OrderBy.Desc=true must survive round-trip")
	assert.Equal(t, "created_at", result.OrderBy[0].Field)
}
