// Package compiler tests SQL generation with parameterized queries.
// [traces-to: ALL]
package compiler

import (
	"strings"
	"testing"

	"github.com/motadata/platform/services/data-access-layer/internal/parser"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCompile_Select_Basic(t *testing.T) {
	qs := &parser.QueryStruct{
		Operation: "select",
		Table:     "users",
		Columns:   []string{"id", "email"},
		Limit:     20,
	}
	cq, err := Compile(qs)
	require.NoError(t, err)
	assert.Contains(t, cq.SQL, "SELECT id, email FROM users")
	assert.Contains(t, cq.SQL, "LIMIT 20")
	assert.False(t, cq.IsDuckDB)
}

func TestCompile_Select_WithFilters(t *testing.T) {
	qs := &parser.QueryStruct{
		Operation: "select",
		Table:     "roles",
		Columns:   []string{"*"},
		Filters: []parser.Filter{
			{Field: "name", Operator: "eq", Value: "Admin"},
			{Field: "is_deleted", Operator: "eq", Value: false},
		},
		Limit: 10,
	}
	cq, err := Compile(qs)
	require.NoError(t, err)
	assert.Contains(t, cq.SQL, "WHERE name = $1 AND is_deleted = $2")
	assert.Len(t, cq.Args, 2)
	assert.Equal(t, "Admin", cq.Args[0])
	assert.Equal(t, false, cq.Args[1])
}

func TestCompile_Select_EnforcePagination_Default(t *testing.T) {
	qs := &parser.QueryStruct{
		Operation: "select",
		Table:     "users",
		Limit:     0, // should default to 100
	}
	cq, err := Compile(qs)
	require.NoError(t, err)
	assert.Contains(t, cq.SQL, "LIMIT 100")
}

func TestCompile_Select_EnforcePagination_Max(t *testing.T) {
	qs := &parser.QueryStruct{
		Operation: "select",
		Table:     "users",
		Limit:     5000, // should cap at 1000
	}
	cq, err := Compile(qs)
	require.NoError(t, err)
	assert.Contains(t, cq.SQL, "LIMIT 1000")
}

func TestCompile_Select_WithOrderBy(t *testing.T) {
	qs := &parser.QueryStruct{
		Operation: "select",
		Table:     "users",
		OrderBy: []parser.OrderBy{
			{Field: "created_at", Desc: true},
			{Field: "name", Desc: false},
		},
		Limit: 20,
	}
	cq, err := Compile(qs)
	require.NoError(t, err)
	assert.Contains(t, cq.SQL, "ORDER BY created_at DESC, name ASC")
}

func TestCompile_Select_WithOffset(t *testing.T) {
	qs := &parser.QueryStruct{
		Operation: "select",
		Table:     "users",
		Limit:     20,
		Offset:    40,
	}
	cq, err := Compile(qs)
	require.NoError(t, err)
	assert.Contains(t, cq.SQL, "OFFSET 40")
}

func TestCompile_Insert(t *testing.T) {
	qs := &parser.QueryStruct{
		Operation: "insert",
		Table:     "roles",
		Data: map[string]interface{}{
			"id":   "role-1",
			"name": "Admin",
		},
		Returning: []string{"id"},
	}
	cq, err := Compile(qs)
	require.NoError(t, err)
	assert.True(t, strings.HasPrefix(cq.SQL, "INSERT INTO roles"))
	assert.Contains(t, cq.SQL, "RETURNING id")
	assert.Len(t, cq.Args, 2)
}

func TestCompile_Update(t *testing.T) {
	qs := &parser.QueryStruct{
		Operation: "update",
		Table:     "roles",
		Data: map[string]interface{}{
			"name": "Super Admin",
		},
		Filters: []parser.Filter{
			{Field: "id", Operator: "eq", Value: "role-1"},
		},
		Returning: []string{"id", "name"},
	}
	cq, err := Compile(qs)
	require.NoError(t, err)
	assert.True(t, strings.HasPrefix(cq.SQL, "UPDATE roles SET"))
	assert.Contains(t, cq.SQL, "WHERE id = $2")
	assert.Contains(t, cq.SQL, "RETURNING id, name")
	assert.Len(t, cq.Args, 2)
}

func TestCompile_Delete(t *testing.T) {
	qs := &parser.QueryStruct{
		Operation: "delete",
		Table:     "sessions",
		Filters: []parser.Filter{
			{Field: "id", Operator: "eq", Value: "sess-1"},
		},
	}
	cq, err := Compile(qs)
	require.NoError(t, err)
	assert.True(t, strings.HasPrefix(cq.SQL, "DELETE FROM sessions"))
	assert.Contains(t, cq.SQL, "WHERE id = $1")
	assert.Len(t, cq.Args, 1)
}

func TestCompile_Count(t *testing.T) {
	qs := &parser.QueryStruct{
		Operation: "count",
		Table:     "users",
		Filters: []parser.Filter{
			{Field: "status", Operator: "eq", Value: "active"},
		},
	}
	cq, err := Compile(qs)
	require.NoError(t, err)
	assert.True(t, strings.HasPrefix(cq.SQL, "SELECT COUNT(*) FROM users"))
	assert.Contains(t, cq.SQL, "WHERE status = $1")
}

func TestCompile_Aggregate(t *testing.T) {
	qs := &parser.QueryStruct{
		Operation: "aggregate",
		Table:     "incidents",
		GroupBy:   []string{"status"},
		Aggregates: []parser.Aggregate{
			{Function: "count", Field: "id", Alias: "cnt"},
		},
	}
	cq, err := Compile(qs)
	require.NoError(t, err)
	assert.Contains(t, cq.SQL, "COUNT(id) AS cnt")
	assert.Contains(t, cq.SQL, "GROUP BY status")
	assert.True(t, cq.IsDuckDB)
}

func TestCompile_Nil(t *testing.T) {
	_, err := Compile(nil)
	assert.Error(t, err)
}

func TestCompile_UnknownOp(t *testing.T) {
	qs := &parser.QueryStruct{Operation: "merge", Table: "x"}
	_, err := Compile(qs)
	assert.Error(t, err)
}

func TestCompile_InsertNoData(t *testing.T) {
	qs := &parser.QueryStruct{Operation: "insert", Table: "x"}
	_, err := Compile(qs)
	assert.Error(t, err)
}

func TestCompile_Filter_In(t *testing.T) {
	qs := &parser.QueryStruct{
		Operation: "select",
		Table:     "users",
		Filters: []parser.Filter{
			{Field: "id", Operator: "in", Value: []interface{}{"a", "b", "c"}},
		},
		Limit: 10,
	}
	cq, err := Compile(qs)
	require.NoError(t, err)
	assert.Contains(t, cq.SQL, "id IN ($1, $2, $3)")
	assert.Len(t, cq.Args, 3)
}

func TestCompile_Filter_Between(t *testing.T) {
	qs := &parser.QueryStruct{
		Operation: "select",
		Table:     "events",
		Filters: []parser.Filter{
			{Field: "created_at", Operator: "between", Value: []interface{}{"2025-01-01", "2025-12-31"}},
		},
		Limit: 10,
	}
	cq, err := Compile(qs)
	require.NoError(t, err)
	assert.Contains(t, cq.SQL, "created_at BETWEEN $1 AND $2")
	assert.Len(t, cq.Args, 2)
}

func TestCompile_Filter_IsNull(t *testing.T) {
	qs := &parser.QueryStruct{
		Operation: "select",
		Table:     "users",
		Filters: []parser.Filter{
			{Field: "deleted_at", Operator: "is_null"},
		},
		Limit: 10,
	}
	cq, err := Compile(qs)
	require.NoError(t, err)
	assert.Contains(t, cq.SQL, "deleted_at IS NULL")
	assert.Empty(t, cq.Args)
}

func TestCompile_Filter_Like(t *testing.T) {
	qs := &parser.QueryStruct{
		Operation: "select",
		Table:     "users",
		Filters: []parser.Filter{
			{Field: "email", Operator: "like", Value: "%@example.com"},
		},
		Limit: 10,
	}
	cq, err := Compile(qs)
	require.NoError(t, err)
	assert.Contains(t, cq.SQL, "email LIKE $1")
}

func TestCompile_Filter_Gt_Lt(t *testing.T) {
	qs := &parser.QueryStruct{
		Operation: "select",
		Table:     "events",
		Filters: []parser.Filter{
			{Field: "age", Operator: "gt", Value: 18},
			{Field: "score", Operator: "lt", Value: 100},
		},
		Limit: 10,
	}
	cq, err := Compile(qs)
	require.NoError(t, err)
	assert.Contains(t, cq.SQL, "age > $1")
	assert.Contains(t, cq.SQL, "score < $2")
}

func TestCompileBatch(t *testing.T) {
	ops := []parser.QueryStruct{
		{Operation: "insert", Table: "roles", Data: map[string]interface{}{"id": "1", "name": "a"}},
		{Operation: "insert", Table: "perms", Data: map[string]interface{}{"id": "2", "name": "b"}},
	}
	cqs, err := CompileBatch(ops)
	require.NoError(t, err)
	assert.Len(t, cqs, 2)
}

func TestEnforcePagination(t *testing.T) {
	qs := &parser.QueryStruct{Limit: 0}
	EnforcePagination(qs)
	assert.Equal(t, 100, qs.Limit)

	qs2 := &parser.QueryStruct{Limit: 5000}
	EnforcePagination(qs2)
	assert.Equal(t, 1000, qs2.Limit)

	qs3 := &parser.QueryStruct{Limit: 50}
	EnforcePagination(qs3)
	assert.Equal(t, 50, qs3.Limit)
}

func TestCompile_Select_GroupBy_RoutesDuckDB(t *testing.T) {
	qs := &parser.QueryStruct{
		Operation: "select",
		Table:     "incidents",
		Columns:   []string{"status", "COUNT(*)"},
		GroupBy:   []string{"status"},
		Limit:     100,
	}
	cq, err := Compile(qs)
	require.NoError(t, err)
	assert.True(t, cq.IsDuckDB)
	assert.Contains(t, cq.SQL, "GROUP BY status")
}
