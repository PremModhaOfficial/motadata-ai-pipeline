// Package parser tests MsgPack → internal type conversion.
// [traces-to: ALL]
package parser

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/vmihailenco/msgpack/v5"
)

func TestParse_SelectQuery(t *testing.T) {
	qs := QueryStruct{
		Operation: "select",
		Table:     "users",
		Columns:   []string{"id", "email"},
		Filters: []Filter{
			{Field: "status", Operator: "eq", Value: "active"},
		},
		Limit:  50,
		Offset: 10,
	}
	data, err := msgpack.Marshal(qs)
	require.NoError(t, err)

	result, err := Parse(data)
	require.NoError(t, err)
	assert.Equal(t, "select", result.Operation)
	assert.Equal(t, "users", result.Table)
	assert.Equal(t, []string{"id", "email"}, result.Columns)
	assert.Len(t, result.Filters, 1)
	assert.Equal(t, "status", result.Filters[0].Field)
	assert.Equal(t, "eq", result.Filters[0].Operator)
	assert.Equal(t, "active", result.Filters[0].Value)
	assert.Equal(t, 50, result.Limit)
	assert.Equal(t, 10, result.Offset)
}

func TestParse_InsertQuery(t *testing.T) {
	qs := QueryStruct{
		Operation: "insert",
		Table:     "roles",
		Data: map[string]interface{}{
			"id":   "role-1",
			"name": "Admin",
		},
		Returning: []string{"id"},
	}
	data, err := msgpack.Marshal(qs)
	require.NoError(t, err)

	result, err := Parse(data)
	require.NoError(t, err)
	assert.Equal(t, "insert", result.Operation)
	assert.Equal(t, "roles", result.Table)
	assert.Equal(t, "role-1", result.Data["id"])
	assert.Equal(t, "Admin", result.Data["name"])
}

func TestParse_InvalidBytes(t *testing.T) {
	_, err := Parse([]byte("not msgpack"))
	assert.Error(t, err)
}

func TestParseBatch(t *testing.T) {
	ops := []QueryStruct{
		{Operation: "insert", Table: "roles", Data: map[string]interface{}{"id": "1"}},
		{Operation: "insert", Table: "perms", Data: map[string]interface{}{"id": "2"}},
	}
	data, err := msgpack.Marshal(ops)
	require.NoError(t, err)

	result, err := ParseBatch(data)
	require.NoError(t, err)
	assert.Len(t, result, 2)
	assert.Equal(t, "roles", result[0].Table)
	assert.Equal(t, "perms", result[1].Table)
}

func TestParseBatch_InvalidBytes(t *testing.T) {
	_, err := ParseBatch([]byte("bad"))
	assert.Error(t, err)
}

func TestParse_AggregateQuery(t *testing.T) {
	qs := QueryStruct{
		Operation:   "aggregate",
		Table:       "incidents",
		GroupBy:     []string{"status"},
		Aggregates:  []Aggregate{{Function: "count", Field: "id", Alias: "cnt"}},
		ForceDuckDB: true,
	}
	data, err := msgpack.Marshal(qs)
	require.NoError(t, err)

	result, err := Parse(data)
	require.NoError(t, err)
	assert.Equal(t, "aggregate", result.Operation)
	assert.True(t, result.ForceDuckDB)
	assert.Equal(t, []string{"status"}, result.GroupBy)
	assert.Len(t, result.Aggregates, 1)
}
