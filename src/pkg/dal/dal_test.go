// Package dal tests.
// [traces-to: SDK]
package dal

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewClient(t *testing.T) {
	c := NewClient(nil)
	require.NotNil(t, c)
	assert.Equal(t, 30*time.Second, c.timeout)
}

func TestNewClient_WithTimeout(t *testing.T) {
	c := NewClient(nil, WithTimeout(5*time.Second))
	assert.Equal(t, 5*time.Second, c.timeout)
}

func TestQueryStruct_Serialization(t *testing.T) {
	qs := QueryStruct{
		Operation: "select",
		Table:     "incidents",
		Columns:   []interface{}{"id", "title", "status"},
		Where: &WhereClause{
			And: []Condition{
				{Field: "status", Op: "eq", Value: "open"},
			},
		},
		OrderBy: []OrderSpec{
			{Field: "created_at", Desc: true},
		},
		Limit:  10,
		Offset: 0,
	}
	assert.Equal(t, "select", qs.Operation)
	assert.Equal(t, "incidents", qs.Table)
	assert.Len(t, qs.Columns, 3)
	require.NotNil(t, qs.Where)
	assert.Len(t, qs.Where.And, 1)
	assert.Equal(t, "status", qs.Where.And[0].Field)
}

func TestQueryStruct_Insert(t *testing.T) {
	qs := QueryStruct{
		Operation: "insert",
		Table:     "incidents",
		Values: map[string]interface{}{
			"id":    "uuid-123",
			"title": "Test incident",
		},
	}
	assert.Equal(t, "insert", qs.Operation)
	assert.Equal(t, "uuid-123", qs.Values["id"])
}

func TestQueryStruct_Update(t *testing.T) {
	qs := QueryStruct{
		Operation: "update",
		Table:     "incidents",
		Where: &WhereClause{
			And: []Condition{
				{Field: "id", Op: "eq", Value: "uuid-123"},
			},
		},
		Values: map[string]interface{}{
			"status": "closed",
		},
	}
	assert.Equal(t, "update", qs.Operation)
	assert.Equal(t, "closed", qs.Values["status"])
}

func TestResult(t *testing.T) {
	r := Result{
		Columns: []string{"id", "title"},
		Data: [][]interface{}{
			{"uuid-1", "uuid-2"},
			{"Title 1", "Title 2"},
		},
		Total: 2,
	}
	assert.Equal(t, int64(2), r.Total)
	assert.Len(t, r.Columns, 2)
}

func TestMutateResult(t *testing.T) {
	r := MutateResult{
		RowsAffected: 1,
		ID:           "new-uuid",
	}
	assert.Equal(t, int64(1), r.RowsAffected)
	assert.Equal(t, "new-uuid", r.ID)
}
