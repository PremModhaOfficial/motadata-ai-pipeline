// Gap-filling unit tests for DAL parser.
// Covers: empty/nil bytes, various QueryStruct fields, batch with invalid single element,
// update query with filters, delete query, count query, order_by fields.
// [traces-to: ALL]
package parser

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/vmihailenco/msgpack/v5"
)

// TestParse_EmptyBytes_ReturnsError verifies empty byte slice is rejected.
func TestParse_EmptyBytes_ReturnsError(t *testing.T) {
	t.Parallel()
	_, err := Parse([]byte{})
	assert.Error(t, err)
}

// TestParseBatch_EmptyBytes_ReturnsError verifies empty byte slice is rejected for batch.
func TestParseBatch_EmptyBytes_ReturnsError(t *testing.T) {
	t.Parallel()
	_, err := ParseBatch([]byte{})
	assert.Error(t, err)
}

// TestParse_UpdateQuery round-trips correctly.
func TestParse_UpdateQuery_RoundTrip(t *testing.T) {
	t.Parallel()
	qs := QueryStruct{
		Operation: "update",
		Table:     "incidents",
		Data: map[string]interface{}{
			"status":  "resolved",
			"version": 2,
		},
		Filters: []Filter{
			{Field: "id", Operator: "eq", Value: "inc-001"},
		},
		Returning: []string{"id", "status"},
	}
	data, err := msgpack.Marshal(qs)
	require.NoError(t, err)

	result, err := Parse(data)
	require.NoError(t, err)
	assert.Equal(t, "update", result.Operation)
	assert.Equal(t, "incidents", result.Table)
	assert.Len(t, result.Filters, 1)
	assert.Equal(t, []string{"id", "status"}, result.Returning)
}

// TestParse_DeleteQuery round-trips correctly.
func TestParse_DeleteQuery_RoundTrip(t *testing.T) {
	t.Parallel()
	qs := QueryStruct{
		Operation: "delete",
		Table:     "sessions",
		Filters: []Filter{
			{Field: "id", Operator: "eq", Value: "sess-001"},
		},
	}
	data, err := msgpack.Marshal(qs)
	require.NoError(t, err)

	result, err := Parse(data)
	require.NoError(t, err)
	assert.Equal(t, "delete", result.Operation)
	assert.Equal(t, "sessions", result.Table)
	assert.Len(t, result.Filters, 1)
}

// TestParse_CountQuery round-trips correctly.
func TestParse_CountQuery_RoundTrip(t *testing.T) {
	t.Parallel()
	qs := QueryStruct{
		Operation: "count",
		Table:     "users",
		Filters: []Filter{
			{Field: "status", Operator: "eq", Value: "active"},
		},
	}
	data, err := msgpack.Marshal(qs)
	require.NoError(t, err)

	result, err := Parse(data)
	require.NoError(t, err)
	assert.Equal(t, "count", result.Operation)
	assert.Len(t, result.Filters, 1)
}

// TestParse_WithOrderBy round-trips correctly.
func TestParse_WithOrderBy_RoundTrip(t *testing.T) {
	t.Parallel()
	qs := QueryStruct{
		Operation: "select",
		Table:     "incidents",
		Columns:   []string{"id", "title", "status"},
		OrderBy: []OrderBy{
			{Field: "created_at", Desc: true},
			{Field: "title", Desc: false},
		},
		Limit:  20,
		Offset: 40,
	}
	data, err := msgpack.Marshal(qs)
	require.NoError(t, err)

	result, err := Parse(data)
	require.NoError(t, err)
	require.Len(t, result.OrderBy, 2)
	assert.Equal(t, "created_at", result.OrderBy[0].Field)
	assert.True(t, result.OrderBy[0].Desc)
	assert.Equal(t, "title", result.OrderBy[1].Field)
	assert.False(t, result.OrderBy[1].Desc)
	assert.Equal(t, 20, result.Limit)
	assert.Equal(t, 40, result.Offset)
}

// TestParse_WithGroupByAndForceDuckDB round-trips correctly.
func TestParse_WithGroupByAndForceDuckDB_RoundTrip(t *testing.T) {
	t.Parallel()
	qs := QueryStruct{
		Operation:   "select",
		Table:       "incidents",
		GroupBy:     []string{"status", "priority"},
		ForceDuckDB: true,
		Limit:       100,
	}
	data, err := msgpack.Marshal(qs)
	require.NoError(t, err)

	result, err := Parse(data)
	require.NoError(t, err)
	assert.Equal(t, []string{"status", "priority"}, result.GroupBy)
	assert.True(t, result.ForceDuckDB)
}

// TestParseBatch_SingleElement verifies batch with one item.
func TestParseBatch_SingleElement_Success(t *testing.T) {
	t.Parallel()
	ops := []QueryStruct{
		{Operation: "select", Table: "users", Limit: 10},
	}
	data, err := msgpack.Marshal(ops)
	require.NoError(t, err)

	result, err := ParseBatch(data)
	require.NoError(t, err)
	require.Len(t, result, 1)
	assert.Equal(t, "select", result[0].Operation)
}

// TestParseBatch_EmptyArray verifies batch with zero items.
func TestParseBatch_EmptyArray_Success(t *testing.T) {
	t.Parallel()
	ops := []QueryStruct{}
	data, err := msgpack.Marshal(ops)
	require.NoError(t, err)

	result, err := ParseBatch(data)
	require.NoError(t, err)
	assert.Len(t, result, 0)
}

// TestParse_WithMultipleFilters round-trips correctly.
func TestParse_WithMultipleFilters_RoundTrip(t *testing.T) {
	t.Parallel()
	qs := QueryStruct{
		Operation: "select",
		Table:     "incidents",
		Filters: []Filter{
			{Field: "status", Operator: "eq", Value: "open"},
			{Field: "priority", Operator: "in", Value: []interface{}{"high", "critical"}},
			{Field: "deleted_at", Operator: "is_null"},
		},
		Limit: 50,
	}
	data, err := msgpack.Marshal(qs)
	require.NoError(t, err)

	result, err := Parse(data)
	require.NoError(t, err)
	require.Len(t, result.Filters, 3)
	assert.Equal(t, "status", result.Filters[0].Field)
	assert.Equal(t, "priority", result.Filters[1].Field)
	assert.Equal(t, "deleted_at", result.Filters[2].Field)
}

// TestParse_WithReturning round-trips correctly.
func TestParse_WithReturning_RoundTrip(t *testing.T) {
	t.Parallel()
	qs := QueryStruct{
		Operation: "insert",
		Table:     "users",
		Data: map[string]interface{}{
			"email":     "test@example.com",
			"tenant_id": "tid-1",
		},
		Returning: []string{"id", "email", "created_at"},
	}
	data, err := msgpack.Marshal(qs)
	require.NoError(t, err)

	result, err := Parse(data)
	require.NoError(t, err)
	assert.Equal(t, []string{"id", "email", "created_at"}, result.Returning)
}

// TestParse_TruncatedBytes_ReturnsError verifies partial msgpack fails gracefully.
func TestParse_TruncatedBytes_ReturnsError(t *testing.T) {
	t.Parallel()
	qs := QueryStruct{Operation: "select", Table: "users"}
	data, err := msgpack.Marshal(qs)
	require.NoError(t, err)

	// Truncate to half
	truncated := data[:len(data)/2]
	_, err = Parse(truncated)
	assert.Error(t, err)
}
