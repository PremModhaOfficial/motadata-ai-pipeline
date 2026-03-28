// Package querybuilder compiles QueryStruct DSL into parameterized SQL.
// This is the query compilation engine of the DAL service.
// [traces-to: DAL]
package querybuilder

import (
	"fmt"
	"strings"

	dalclient "github.com/motadata/platform/pkg/dal"
)

// Builder compiles QueryStruct to SQL.
type Builder struct{}

// NewBuilder creates a new query builder.
func NewBuilder() *Builder {
	return &Builder{}
}

// Compile converts a QueryStruct into a parameterized SQL string and argument list.
// Schema is prefixed to the table name for tenant isolation: schema.table
func (b *Builder) Compile(schema string, qs *dalclient.QueryStruct) (string, []interface{}, error) {
	if qs == nil {
		return "", nil, fmt.Errorf("querybuilder: query is nil")
	}

	table := qs.Table
	if schema != "" {
		table = fmt.Sprintf("%s.%s", schema, qs.Table)
	}

	switch qs.Operation {
	case "select":
		return b.compileSelect(table, qs)
	case "insert":
		return b.compileInsert(table, qs)
	case "update":
		return b.compileUpdate(table, qs)
	case "delete":
		return b.compileDelete(table, qs)
	default:
		return "", nil, fmt.Errorf("querybuilder: unsupported operation %s", qs.Operation)
	}
}

func (b *Builder) compileSelect(table string, qs *dalclient.QueryStruct) (string, []interface{}, error) {
	cols := "*"
	if len(qs.Columns) > 0 {
		colNames := make([]string, 0, len(qs.Columns))
		for _, c := range qs.Columns {
			colNames = append(colNames, fmt.Sprintf("%v", c))
		}
		cols = strings.Join(colNames, ", ")
	}

	sql := fmt.Sprintf("SELECT %s FROM %s", cols, table)
	args := make([]interface{}, 0)
	argIdx := 1

	if qs.Where != nil {
		whereSQL, whereArgs, nextIdx := b.compileWhere(qs.Where, argIdx)
		sql += " WHERE " + whereSQL
		args = append(args, whereArgs...)
		argIdx = nextIdx
	}

	if len(qs.GroupBy) > 0 {
		sql += " GROUP BY " + strings.Join(qs.GroupBy, ", ")
	}

	if len(qs.OrderBy) > 0 {
		orderClauses := make([]string, 0, len(qs.OrderBy))
		for _, o := range qs.OrderBy {
			dir := "ASC"
			if o.Desc {
				dir = "DESC"
			}
			orderClauses = append(orderClauses, fmt.Sprintf("%s %s", o.Field, dir))
		}
		sql += " ORDER BY " + strings.Join(orderClauses, ", ")
	}

	if qs.Limit > 0 {
		sql += fmt.Sprintf(" LIMIT %d", qs.Limit)
	}
	if qs.Offset > 0 {
		sql += fmt.Sprintf(" OFFSET %d", qs.Offset)
	}

	return sql, args, nil
}

func (b *Builder) compileInsert(table string, qs *dalclient.QueryStruct) (string, []interface{}, error) {
	if len(qs.Values) == 0 {
		return "", nil, fmt.Errorf("querybuilder: insert requires values")
	}

	cols := make([]string, 0, len(qs.Values))
	placeholders := make([]string, 0, len(qs.Values))
	args := make([]interface{}, 0, len(qs.Values))
	idx := 1

	for col, val := range qs.Values {
		cols = append(cols, col)
		placeholders = append(placeholders, fmt.Sprintf("$%d", idx))
		args = append(args, val)
		idx++
	}

	sql := fmt.Sprintf("INSERT INTO %s (%s) VALUES (%s)",
		table, strings.Join(cols, ", "), strings.Join(placeholders, ", "))

	return sql, args, nil
}

func (b *Builder) compileUpdate(table string, qs *dalclient.QueryStruct) (string, []interface{}, error) {
	if len(qs.Values) == 0 {
		return "", nil, fmt.Errorf("querybuilder: update requires values")
	}

	setClauses := make([]string, 0, len(qs.Values))
	args := make([]interface{}, 0, len(qs.Values))
	idx := 1

	for col, val := range qs.Values {
		setClauses = append(setClauses, fmt.Sprintf("%s = $%d", col, idx))
		args = append(args, val)
		idx++
	}

	sql := fmt.Sprintf("UPDATE %s SET %s", table, strings.Join(setClauses, ", "))

	if qs.Where != nil {
		whereSQL, whereArgs, _ := b.compileWhere(qs.Where, idx)
		sql += " WHERE " + whereSQL
		args = append(args, whereArgs...)
	}

	return sql, args, nil
}

func (b *Builder) compileDelete(table string, qs *dalclient.QueryStruct) (string, []interface{}, error) {
	sql := fmt.Sprintf("DELETE FROM %s", table)
	args := make([]interface{}, 0)

	if qs.Where != nil {
		whereSQL, whereArgs, _ := b.compileWhere(qs.Where, 1)
		sql += " WHERE " + whereSQL
		args = append(args, whereArgs...)
	}

	return sql, args, nil
}

func (b *Builder) compileWhere(where *dalclient.WhereClause, startIdx int) (string, []interface{}, int) {
	args := make([]interface{}, 0)
	idx := startIdx
	var parts []string

	if len(where.And) > 0 {
		for _, cond := range where.And {
			sql, condArgs, nextIdx := b.compileCondition(&cond, idx)
			parts = append(parts, sql)
			args = append(args, condArgs...)
			idx = nextIdx
		}
		return strings.Join(parts, " AND "), args, idx
	}

	if len(where.Or) > 0 {
		for _, cond := range where.Or {
			sql, condArgs, nextIdx := b.compileCondition(&cond, idx)
			parts = append(parts, sql)
			args = append(args, condArgs...)
			idx = nextIdx
		}
		return "(" + strings.Join(parts, " OR ") + ")", args, idx
	}

	return "TRUE", args, idx
}

func (b *Builder) compileCondition(cond *dalclient.Condition, idx int) (string, []interface{}, int) {
	switch cond.Op {
	case "eq":
		return fmt.Sprintf("%s = $%d", cond.Field, idx), []interface{}{cond.Value}, idx + 1
	case "neq":
		return fmt.Sprintf("%s != $%d", cond.Field, idx), []interface{}{cond.Value}, idx + 1
	case "lt":
		return fmt.Sprintf("%s < $%d", cond.Field, idx), []interface{}{cond.Value}, idx + 1
	case "lte":
		return fmt.Sprintf("%s <= $%d", cond.Field, idx), []interface{}{cond.Value}, idx + 1
	case "gt":
		return fmt.Sprintf("%s > $%d", cond.Field, idx), []interface{}{cond.Value}, idx + 1
	case "gte":
		return fmt.Sprintf("%s >= $%d", cond.Field, idx), []interface{}{cond.Value}, idx + 1
	case "like":
		return fmt.Sprintf("%s LIKE $%d", cond.Field, idx), []interface{}{cond.Value}, idx + 1
	case "in":
		return fmt.Sprintf("%s = ANY($%d)", cond.Field, idx), []interface{}{cond.Value}, idx + 1
	case "is_null":
		return fmt.Sprintf("%s IS NULL", cond.Field), nil, idx
	case "is_not_null":
		return fmt.Sprintf("%s IS NOT NULL", cond.Field), nil, idx
	default:
		return fmt.Sprintf("%s = $%d", cond.Field, idx), []interface{}{cond.Value}, idx + 1
	}
}
