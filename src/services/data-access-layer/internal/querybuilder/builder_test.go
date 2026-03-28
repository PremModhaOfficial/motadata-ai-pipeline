// [traces-to: DAL]
package querybuilder

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	dalclient "github.com/motadata/platform/pkg/dal"
)

func TestCompileSelect(t *testing.T) {
	b := NewBuilder()
	qs := &dalclient.QueryStruct{
		Operation: "select",
		Table:     "incidents",
		Columns:   []interface{}{"id", "title", "status"},
		Where: &dalclient.WhereClause{
			And: []dalclient.Condition{
				{Field: "status", Op: "eq", Value: "open"},
				{Field: "deleted_at", Op: "is_null"},
			},
		},
		OrderBy: []dalclient.OrderSpec{{Field: "created_at", Desc: true}},
		Limit:   20,
	}

	sql, args, err := b.Compile("t_a1b2c3d4", qs)
	require.NoError(t, err)
	assert.Contains(t, sql, "SELECT id, title, status FROM t_a1b2c3d4.incidents")
	assert.Contains(t, sql, "status = $1")
	assert.Contains(t, sql, "deleted_at IS NULL")
	assert.Contains(t, sql, "ORDER BY created_at DESC")
	assert.Contains(t, sql, "LIMIT 20")
	assert.Equal(t, []interface{}{"open"}, args)
}

func TestCompileInsert(t *testing.T) {
	b := NewBuilder()
	qs := &dalclient.QueryStruct{
		Operation: "insert",
		Table:     "incidents",
		Values:    map[string]interface{}{"id": "123", "title": "Test"},
	}

	sql, args, err := b.Compile("t_a1b2c3d4", qs)
	require.NoError(t, err)
	assert.Contains(t, sql, "INSERT INTO t_a1b2c3d4.incidents")
	assert.Len(t, args, 2)
}

func TestCompileUpdate(t *testing.T) {
	b := NewBuilder()
	qs := &dalclient.QueryStruct{
		Operation: "update",
		Table:     "incidents",
		Values:    map[string]interface{}{"title": "Updated"},
		Where:     &dalclient.WhereClause{And: []dalclient.Condition{{Field: "id", Op: "eq", Value: "123"}}},
	}

	sql, args, err := b.Compile("t_a1b2c3d4", qs)
	require.NoError(t, err)
	assert.Contains(t, sql, "UPDATE t_a1b2c3d4.incidents SET")
	assert.Contains(t, sql, "WHERE id =")
	assert.Len(t, args, 2)
}

func TestCompileDelete(t *testing.T) {
	b := NewBuilder()
	qs := &dalclient.QueryStruct{
		Operation: "delete",
		Table:     "watchers",
		Where:     &dalclient.WhereClause{And: []dalclient.Condition{{Field: "id", Op: "eq", Value: "456"}}},
	}

	sql, args, err := b.Compile("t_a1b2c3d4", qs)
	require.NoError(t, err)
	assert.Contains(t, sql, "DELETE FROM t_a1b2c3d4.watchers WHERE id =")
	assert.Equal(t, []interface{}{"456"}, args)
}

func TestCompileNoSchema(t *testing.T) {
	b := NewBuilder()
	qs := &dalclient.QueryStruct{
		Operation: "select",
		Table:     "_mgmt.tenants",
		Columns:   []interface{}{"id"},
		Limit:     1,
	}

	sql, _, err := b.Compile("", qs)
	require.NoError(t, err)
	assert.Contains(t, sql, "FROM _mgmt.tenants")
}
