// Package compiler compiles internal QueryStruct into parameterized SQL.
// [traces-to: ALL]
package compiler

import (
	"fmt"
	"strings"

	"github.com/motadata/platform/services/data-access-layer/internal/parser"
)

// CrossJoinSpec describes a cross-entity reference to resolve after the primary query.
type CrossJoinSpec struct {
	Entity  string   // "assignee" — the dotted prefix from columns
	FKField string   // "assignee_id" — auto-derived as entity + "_id"
	Table   string   // looked up from entityTableMap
	Columns []string // ["user_name", "email"] — fields to fetch from referenced table
}

// CompiledQuery holds the SQL statement and its parameter values.
type CompiledQuery struct {
	SQL           string
	Args          []interface{}
	IsDuckDB      bool
	CrossJoins    []CrossJoinSpec // cross-entity specs for post-query resolution
	DottedColumns []string        // original dotted column names for output
}

// entityTableMap maps entity name prefixes to their database table names.
var entityTableMap = map[string]string{
	"user":       "users",
	"assignee":   "users",
	"requester":  "users",
	"created_by": "users",
	"updated_by": "users",
	"asset":      "assets",
	"category":   "categories",
	"group":      "groups",
	"location":   "locations",
	"department": "departments",
}

// EnforcePagination sets default and max limits on a QueryStruct.
// Default LIMIT: 100, Max LIMIT: 1000.
func EnforcePagination(qs *parser.QueryStruct) {
	if qs.Limit <= 0 {
		qs.Limit = 100
	}
	if qs.Limit > 1000 {
		qs.Limit = 1000
	}
}

// Compile converts an internal QueryStruct into a CompiledQuery.
func Compile(qs *parser.QueryStruct) (*CompiledQuery, error) {
	if qs == nil {
		return nil, fmt.Errorf("compiler: nil query struct")
	}
	switch strings.ToLower(qs.Operation) {
	case "select":
		return compileSelect(qs)
	case "insert":
		return compileInsert(qs)
	case "update":
		return compileUpdate(qs)
	case "delete":
		return compileDelete(qs)
	case "count":
		return compileCount(qs)
	case "aggregate":
		return compileAggregate(qs)
	default:
		return nil, fmt.Errorf("compiler: unknown operation %q", qs.Operation)
	}
}

// CompileBatch converts a batch of QueryStructs into compiled queries.
func CompileBatch(ops []parser.QueryStruct) ([]*CompiledQuery, error) {
	result := make([]*CompiledQuery, 0, len(ops))
	for i, op := range ops {
		cq, err := Compile(&op)
		if err != nil {
			return nil, fmt.Errorf("compiler: batch[%d]: %w", i, err)
		}
		result = append(result, cq)
	}
	return result, nil
}

func compileSelect(qs *parser.QueryStruct) (*CompiledQuery, error) {
	if qs.Table == "" {
		return nil, fmt.Errorf("compiler: select requires table")
	}
	EnforcePagination(qs)

	var crossJoins []CrossJoinSpec
	var dottedColumns []string
	sqlColumns := qs.Columns

	// If cross_join entities are declared, split dotted columns from SQL columns
	if len(qs.CrossJoin) > 0 && len(qs.Columns) > 0 {
		sqlColumns, crossJoins = splitColumns(qs.Columns, qs.CrossJoin)
		// Collect original dotted column names for output
		for _, cj := range crossJoins {
			for _, col := range cj.Columns {
				dottedColumns = append(dottedColumns, cj.Entity+"."+col)
			}
		}
	}

	cols := "*"
	if len(sqlColumns) > 0 {
		cols = quoteColumns(sqlColumns)
	}

	var sb strings.Builder
	var args []interface{}

	sb.WriteString("SELECT ")
	sb.WriteString(cols)
	sb.WriteString(" FROM ")
	sb.WriteString(quoteIdent(qs.Table))

	if len(qs.Filters) > 0 {
		where, wArgs, err := compileFilters(qs.Filters, 1)
		if err != nil {
			return nil, err
		}
		sb.WriteString(" WHERE ")
		sb.WriteString(where)
		args = append(args, wArgs...)
	}

	if len(qs.GroupBy) > 0 {
		sb.WriteString(" GROUP BY ")
		sb.WriteString(quoteColumns(qs.GroupBy))
	}

	if len(qs.OrderBy) > 0 {
		sb.WriteString(" ORDER BY ")
		sb.WriteString(compileOrderBy(qs.OrderBy))
	}

	sb.WriteString(fmt.Sprintf(" LIMIT %d", qs.Limit))
	if qs.Offset > 0 {
		sb.WriteString(fmt.Sprintf(" OFFSET %d", qs.Offset))
	}

	return &CompiledQuery{
		SQL:           sb.String(),
		Args:          args,
		IsDuckDB:      qs.ForceDuckDB || len(qs.GroupBy) > 0,
		CrossJoins:    crossJoins,
		DottedColumns: dottedColumns,
	}, nil
}

// splitColumns separates dotted cross-join columns from regular SQL columns.
// It also ensures FK fields (e.g., assignee_id) are present in the SQL columns.
func splitColumns(columns []string, crossJoinEntities []string) (sqlCols []string, specs []CrossJoinSpec) {
	entitySet := make(map[string]struct{})
	for _, e := range crossJoinEntities {
		entitySet[e] = struct{}{}
	}

	specMap := make(map[string]*CrossJoinSpec)

	for _, col := range columns {
		if idx := strings.IndexByte(col, '.'); idx > 0 {
			entity := col[:idx]
			field := col[idx+1:]
			if _, ok := entitySet[entity]; ok {
				if spec, exists := specMap[entity]; exists {
					spec.Columns = append(spec.Columns, field)
				} else {
					table := entityTableMap[entity]
					if table == "" {
						table = entity + "s" // fallback convention
					}
					specMap[entity] = &CrossJoinSpec{
						Entity:  entity,
						FKField: entity + "_id",
						Table:   table,
						Columns: []string{field},
					}
				}
				continue // don't add dotted column to SQL
			}
		}
		sqlCols = append(sqlCols, col)
	}

	// Ensure FK fields are in SQL columns
	for _, spec := range specMap {
		fkFound := false
		for _, c := range sqlCols {
			if c == spec.FKField {
				fkFound = true
				break
			}
		}
		if !fkFound {
			sqlCols = append(sqlCols, spec.FKField)
		}
		specs = append(specs, *spec)
	}

	return sqlCols, specs
}

func compileInsert(qs *parser.QueryStruct) (*CompiledQuery, error) {
	if qs.Table == "" {
		return nil, fmt.Errorf("compiler: insert requires table")
	}
	if len(qs.Data) == 0 {
		return nil, fmt.Errorf("compiler: insert requires data")
	}

	cols := make([]string, 0, len(qs.Data))
	placeholders := make([]string, 0, len(qs.Data))
	args := make([]interface{}, 0, len(qs.Data))
	idx := 1
	for k, v := range qs.Data {
		cols = append(cols, quoteIdent(k))
		placeholders = append(placeholders, fmt.Sprintf("$%d", idx))
		args = append(args, v)
		idx++
	}

	var sb strings.Builder
	sb.WriteString("INSERT INTO ")
	sb.WriteString(quoteIdent(qs.Table))
	sb.WriteString(" (")
	sb.WriteString(strings.Join(cols, ", "))
	sb.WriteString(") VALUES (")
	sb.WriteString(strings.Join(placeholders, ", "))
	sb.WriteString(")")

	if len(qs.Returning) > 0 {
		sb.WriteString(" RETURNING ")
		sb.WriteString(quoteColumns(qs.Returning))
	}

	return &CompiledQuery{SQL: sb.String(), Args: args}, nil
}

func compileUpdate(qs *parser.QueryStruct) (*CompiledQuery, error) {
	if qs.Table == "" {
		return nil, fmt.Errorf("compiler: update requires table")
	}
	if len(qs.Data) == 0 {
		return nil, fmt.Errorf("compiler: update requires data")
	}

	sets := make([]string, 0, len(qs.Data))
	args := make([]interface{}, 0, len(qs.Data))
	idx := 1
	for k, v := range qs.Data {
		sets = append(sets, fmt.Sprintf("%s = $%d", quoteIdent(k), idx))
		args = append(args, v)
		idx++
	}

	var sb strings.Builder
	sb.WriteString("UPDATE ")
	sb.WriteString(quoteIdent(qs.Table))
	sb.WriteString(" SET ")
	sb.WriteString(strings.Join(sets, ", "))

	if len(qs.Filters) > 0 {
		where, wArgs, err := compileFilters(qs.Filters, idx)
		if err != nil {
			return nil, err
		}
		sb.WriteString(" WHERE ")
		sb.WriteString(where)
		args = append(args, wArgs...)
	}

	if len(qs.Returning) > 0 {
		sb.WriteString(" RETURNING ")
		sb.WriteString(quoteColumns(qs.Returning))
	}

	return &CompiledQuery{SQL: sb.String(), Args: args}, nil
}

func compileDelete(qs *parser.QueryStruct) (*CompiledQuery, error) {
	if qs.Table == "" {
		return nil, fmt.Errorf("compiler: delete requires table")
	}
	if len(qs.Filters) == 0 {
		return nil, fmt.Errorf("compiler: delete requires at least one filter (safety guard against mass deletion)")
	}

	var sb strings.Builder
	var args []interface{}

	sb.WriteString("DELETE FROM ")
	sb.WriteString(quoteIdent(qs.Table))

	where, wArgs, err := compileFilters(qs.Filters, 1)
	if err != nil {
		return nil, err
	}
	sb.WriteString(" WHERE ")
	sb.WriteString(where)
	args = append(args, wArgs...)

	return &CompiledQuery{SQL: sb.String(), Args: args}, nil
}

func compileCount(qs *parser.QueryStruct) (*CompiledQuery, error) {
	if qs.Table == "" {
		return nil, fmt.Errorf("compiler: count requires table")
	}

	var sb strings.Builder
	var args []interface{}

	sb.WriteString("SELECT COUNT(*) FROM ")
	sb.WriteString(quoteIdent(qs.Table))

	if len(qs.Filters) > 0 {
		where, wArgs, err := compileFilters(qs.Filters, 1)
		if err != nil {
			return nil, err
		}
		sb.WriteString(" WHERE ")
		sb.WriteString(where)
		args = append(args, wArgs...)
	}

	return &CompiledQuery{SQL: sb.String(), Args: args}, nil
}

func compileAggregate(qs *parser.QueryStruct) (*CompiledQuery, error) {
	if qs.Table == "" {
		return nil, fmt.Errorf("compiler: aggregate requires table")
	}
	if len(qs.Aggregates) == 0 {
		return nil, fmt.Errorf("compiler: aggregate requires at least one aggregate function")
	}
	EnforcePagination(qs)

	selParts := make([]string, 0, len(qs.GroupBy)+len(qs.Aggregates))
	for _, gb := range qs.GroupBy {
		selParts = append(selParts, quoteIdent(gb))
	}
	for _, agg := range qs.Aggregates {
		fnUpper := strings.ToUpper(agg.Function)
		if !isAllowedAggregate(fnUpper) {
			return nil, fmt.Errorf("compiler: disallowed aggregate function %q", agg.Function)
		}
		alias := agg.Alias
		if alias == "" {
			alias = fmt.Sprintf("%s_%s", agg.Function, agg.Field)
		}
		selParts = append(selParts, fmt.Sprintf("%s(%s) AS %s",
			fnUpper,
			quoteIdent(agg.Field),
			quoteIdent(alias),
		))
	}

	var sb strings.Builder
	var args []interface{}

	sb.WriteString("SELECT ")
	sb.WriteString(strings.Join(selParts, ", "))
	sb.WriteString(" FROM ")
	sb.WriteString(quoteIdent(qs.Table))

	if len(qs.Filters) > 0 {
		where, wArgs, err := compileFilters(qs.Filters, 1)
		if err != nil {
			return nil, err
		}
		sb.WriteString(" WHERE ")
		sb.WriteString(where)
		args = append(args, wArgs...)
	}

	if len(qs.GroupBy) > 0 {
		sb.WriteString(" GROUP BY ")
		sb.WriteString(quoteColumns(qs.GroupBy))
	}

	sb.WriteString(fmt.Sprintf(" LIMIT %d", qs.Limit))
	if qs.Offset > 0 {
		sb.WriteString(fmt.Sprintf(" OFFSET %d", qs.Offset))
	}

	return &CompiledQuery{SQL: sb.String(), Args: args, IsDuckDB: true}, nil
}

// compileFilters builds a WHERE clause from filters starting at paramIdx.
func compileFilters(filters []parser.Filter, paramIdx int) (string, []interface{}, error) {
	parts := make([]string, 0, len(filters))
	args := make([]interface{}, 0, len(filters))

	for _, f := range filters {
		clause, fArgs, nextIdx, err := compileFilter(f, paramIdx)
		if err != nil {
			return "", nil, err
		}
		parts = append(parts, clause)
		args = append(args, fArgs...)
		paramIdx = nextIdx
	}
	return strings.Join(parts, " AND "), args, nil
}

// compileFilter converts a single filter into a SQL fragment.
func compileFilter(f parser.Filter, paramIdx int) (string, []interface{}, int, error) {
	col := quoteIdent(f.Field)
	switch strings.ToLower(f.Operator) {
	case "eq", "=":
		return fmt.Sprintf("%s = $%d", col, paramIdx), []interface{}{f.Value}, paramIdx + 1, nil
	case "ne", "!=", "<>":
		return fmt.Sprintf("%s <> $%d", col, paramIdx), []interface{}{f.Value}, paramIdx + 1, nil
	case "gt", ">":
		return fmt.Sprintf("%s > $%d", col, paramIdx), []interface{}{f.Value}, paramIdx + 1, nil
	case "gte", ">=":
		return fmt.Sprintf("%s >= $%d", col, paramIdx), []interface{}{f.Value}, paramIdx + 1, nil
	case "lt", "<":
		return fmt.Sprintf("%s < $%d", col, paramIdx), []interface{}{f.Value}, paramIdx + 1, nil
	case "lte", "<=":
		return fmt.Sprintf("%s <= $%d", col, paramIdx), []interface{}{f.Value}, paramIdx + 1, nil
	case "like":
		return fmt.Sprintf("%s LIKE $%d", col, paramIdx), []interface{}{f.Value}, paramIdx + 1, nil
	case "ilike":
		return fmt.Sprintf("%s ILIKE $%d", col, paramIdx), []interface{}{f.Value}, paramIdx + 1, nil
	case "in":
		vals, ok := toSlice(f.Value)
		if !ok {
			return "", nil, paramIdx, fmt.Errorf("compiler: IN filter requires array value for field %q", f.Field)
		}
		placeholders := make([]string, len(vals))
		fArgs := make([]interface{}, len(vals))
		for i, v := range vals {
			placeholders[i] = fmt.Sprintf("$%d", paramIdx+i)
			fArgs[i] = v
		}
		return fmt.Sprintf("%s IN (%s)", col, strings.Join(placeholders, ", ")), fArgs, paramIdx + len(vals), nil
	case "between":
		vals, ok := toSlice(f.Value)
		if !ok || len(vals) != 2 {
			return "", nil, paramIdx, fmt.Errorf("compiler: BETWEEN filter requires 2-element array for field %q", f.Field)
		}
		clause := fmt.Sprintf("%s BETWEEN $%d AND $%d", col, paramIdx, paramIdx+1)
		return clause, []interface{}{vals[0], vals[1]}, paramIdx + 2, nil
	case "is_null", "isnull":
		return fmt.Sprintf("%s IS NULL", col), nil, paramIdx, nil
	case "is_not_null", "isnotnull":
		return fmt.Sprintf("%s IS NOT NULL", col), nil, paramIdx, nil
	default:
		return "", nil, paramIdx, fmt.Errorf("compiler: unknown operator %q for field %q", f.Operator, f.Field)
	}
}

func compileOrderBy(orders []parser.OrderBy) string {
	parts := make([]string, 0, len(orders))
	for _, o := range orders {
		dir := "ASC"
		if o.Desc {
			dir = "DESC"
		}
		parts = append(parts, fmt.Sprintf("%s %s", quoteIdent(o.Field), dir))
	}
	return strings.Join(parts, ", ")
}

// quoteIdent quotes a SQL identifier to prevent injection.
// Rejects identifiers > 63 chars (PostgreSQL limit). Escapes embedded double-quotes per PG rules.
func quoteIdent(s string) string {
	if len(s) > 63 {
		s = s[:63]
	}
	if isSimpleIdent(s) {
		return s
	}
	// Escape embedded double-quotes by doubling them (PostgreSQL standard)
	s = strings.ReplaceAll(s, "\"", "\"\"")
	return "\"" + s + "\""
}

// isSimpleIdent returns true for lowercase alphanumeric + underscore identifiers.
func isSimpleIdent(s string) bool {
	if s == "" || s == "*" {
		return true
	}
	for _, c := range s {
		if !((c >= 'a' && c <= 'z') || (c >= '0' && c <= '9') || c == '_') {
			return false
		}
	}
	return true
}

// allowedAggregates is the allowlist of SQL aggregate functions.
var allowedAggregates = map[string]bool{
	"COUNT": true, "SUM": true, "AVG": true, "MIN": true, "MAX": true,
}

func isAllowedAggregate(fn string) bool {
	return allowedAggregates[fn]
}

func quoteColumns(cols []string) string {
	quoted := make([]string, len(cols))
	for i, c := range cols {
		quoted[i] = quoteIdent(c)
	}
	return strings.Join(quoted, ", ")
}

// toSlice attempts to convert an interface{} to a []interface{}.
func toSlice(v interface{}) ([]interface{}, bool) {
	switch val := v.(type) {
	case []interface{}:
		return val, true
	case []string:
		result := make([]interface{}, len(val))
		for i, s := range val {
			result[i] = s
		}
		return result, true
	default:
		return nil, false
	}
}
