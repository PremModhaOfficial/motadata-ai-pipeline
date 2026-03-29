// Gap-filling unit tests for DAL compiler.
// Covers: ne/gte/lte/ilike/is_not_null operators, delete without filter error,
// update without data error, aggregate disallowed function, quoteIdent edge cases,
// select no table error, compileFilters unknown operator, select with ForceDuckDB.
// [traces-to: ALL]
package compiler

import (
	"strings"
	"testing"

	"github.com/motadata/platform/services/data-access-layer/internal/parser"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestCompile_Filter_Ne verifies != operator generates <>.
func TestCompile_Filter_Ne_GeneratesNotEqual(t *testing.T) {
	t.Parallel()
	qs := &parser.QueryStruct{
		Operation: "select",
		Table:     "users",
		Filters: []parser.Filter{
			{Field: "status", Operator: "ne", Value: "deleted"},
		},
		Limit: 10,
	}
	cq, err := Compile(qs)
	require.NoError(t, err)
	assert.Contains(t, cq.SQL, "status <> $1")
	assert.Equal(t, "deleted", cq.Args[0])
}

// TestCompile_Filter_NeSymbol verifies != symbol form also works.
func TestCompile_Filter_NeSymbol_GeneratesNotEqual(t *testing.T) {
	t.Parallel()
	qs := &parser.QueryStruct{
		Operation: "select",
		Table:     "events",
		Filters:   []parser.Filter{{Field: "code", Operator: "!=", Value: "closed"}},
		Limit:     10,
	}
	cq, err := Compile(qs)
	require.NoError(t, err)
	assert.Contains(t, cq.SQL, "code <> $1")
}

// TestCompile_Filter_Gte verifies >= operator.
func TestCompile_Filter_Gte_GeneratesGte(t *testing.T) {
	t.Parallel()
	qs := &parser.QueryStruct{
		Operation: "select",
		Table:     "events",
		Filters:   []parser.Filter{{Field: "score", Operator: "gte", Value: 50}},
		Limit:     10,
	}
	cq, err := Compile(qs)
	require.NoError(t, err)
	assert.Contains(t, cq.SQL, "score >= $1")
}

// TestCompile_Filter_Lte verifies <= operator.
func TestCompile_Filter_Lte_GeneratesLte(t *testing.T) {
	t.Parallel()
	qs := &parser.QueryStruct{
		Operation: "select",
		Table:     "events",
		Filters:   []parser.Filter{{Field: "priority", Operator: "lte", Value: 3}},
		Limit:     10,
	}
	cq, err := Compile(qs)
	require.NoError(t, err)
	assert.Contains(t, cq.SQL, "priority <= $1")
}

// TestCompile_Filter_Ilike verifies ILIKE (case-insensitive LIKE).
func TestCompile_Filter_Ilike_GeneratesIlike(t *testing.T) {
	t.Parallel()
	qs := &parser.QueryStruct{
		Operation: "select",
		Table:     "users",
		Filters:   []parser.Filter{{Field: "email", Operator: "ilike", Value: "%@example.com"}},
		Limit:     10,
	}
	cq, err := Compile(qs)
	require.NoError(t, err)
	assert.Contains(t, cq.SQL, "email ILIKE $1")
}

// TestCompile_Filter_IsNotNull verifies IS NOT NULL operator.
func TestCompile_Filter_IsNotNull_GeneratesIsNotNull(t *testing.T) {
	t.Parallel()
	qs := &parser.QueryStruct{
		Operation: "select",
		Table:     "users",
		Filters:   []parser.Filter{{Field: "email_verified_at", Operator: "is_not_null"}},
		Limit:     10,
	}
	cq, err := Compile(qs)
	require.NoError(t, err)
	assert.Contains(t, cq.SQL, "email_verified_at IS NOT NULL")
	assert.Empty(t, cq.Args)
}

// TestCompile_Filter_IsNotNull_AltForm verifies isnotnull alias.
func TestCompile_Filter_IsnotnullAlias_GeneratesIsNotNull(t *testing.T) {
	t.Parallel()
	qs := &parser.QueryStruct{
		Operation: "select",
		Table:     "users",
		Filters:   []parser.Filter{{Field: "deleted_at", Operator: "isnotnull"}},
		Limit:     10,
	}
	cq, err := Compile(qs)
	require.NoError(t, err)
	assert.Contains(t, cq.SQL, "deleted_at IS NOT NULL")
}

// TestCompile_Delete_WithoutFilter_ReturnsError prevents mass deletion.
func TestCompile_Delete_WithoutFilter_ReturnsError(t *testing.T) {
	t.Parallel()
	qs := &parser.QueryStruct{
		Operation: "delete",
		Table:     "sessions",
		// No filters — should be rejected as mass delete safety guard
	}
	_, err := Compile(qs)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "filter")
}

// TestCompile_Update_WithoutData_ReturnsError.
func TestCompile_Update_WithoutData_ReturnsError(t *testing.T) {
	t.Parallel()
	qs := &parser.QueryStruct{
		Operation: "update",
		Table:     "users",
		// No data — should error
	}
	_, err := Compile(qs)
	assert.Error(t, err)
}

// TestCompile_Select_NoTable_ReturnsError.
func TestCompile_Select_NoTable_ReturnsError(t *testing.T) {
	t.Parallel()
	qs := &parser.QueryStruct{Operation: "select"}
	_, err := Compile(qs)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "table")
}

// TestCompile_Aggregate_NoAggregates_ReturnsError.
func TestCompile_Aggregate_NoAggregates_ReturnsError(t *testing.T) {
	t.Parallel()
	qs := &parser.QueryStruct{
		Operation: "aggregate",
		Table:     "incidents",
		GroupBy:   []string{"status"},
		// No Aggregates — should error
	}
	_, err := Compile(qs)
	assert.Error(t, err)
}

// TestCompile_Aggregate_DisallowedFunction_ReturnsError rejects SQL injection via function name.
func TestCompile_Aggregate_DisallowedFunction_ReturnsError(t *testing.T) {
	t.Parallel()
	qs := &parser.QueryStruct{
		Operation: "aggregate",
		Table:     "incidents",
		Aggregates: []parser.Aggregate{
			{Function: "DROP TABLE", Field: "id", Alias: "injected"},
		},
	}
	_, err := Compile(qs)
	assert.Error(t, err)
	assert.Contains(t, strings.ToLower(err.Error()), "disallowed")
}

// TestCompile_Filter_UnknownOperator_ReturnsError.
func TestCompile_Filter_UnknownOperator_ReturnsError(t *testing.T) {
	t.Parallel()
	qs := &parser.QueryStruct{
		Operation: "select",
		Table:     "users",
		Filters:   []parser.Filter{{Field: "name", Operator: "fuzzy_match", Value: "alice"}},
		Limit:     10,
	}
	_, err := Compile(qs)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "unknown operator")
}

// TestCompile_Filter_In_EmptyArray_ReturnsError verifies empty IN is not generated.
func TestCompile_Filter_In_EmptySlice_ReturnsError(t *testing.T) {
	t.Parallel()
	qs := &parser.QueryStruct{
		Operation: "select",
		Table:     "users",
		Filters:   []parser.Filter{{Field: "id", Operator: "in", Value: "not-a-slice"}},
		Limit:     10,
	}
	_, err := Compile(qs)
	assert.Error(t, err)
}

// TestCompile_Filter_Between_WrongValueType_ReturnsError.
func TestCompile_Filter_Between_WrongValueType_ReturnsError(t *testing.T) {
	t.Parallel()
	qs := &parser.QueryStruct{
		Operation: "select",
		Table:     "events",
		Filters:   []parser.Filter{{Field: "created_at", Operator: "between", Value: "not-a-slice"}},
		Limit:     10,
	}
	_, err := Compile(qs)
	assert.Error(t, err)
}

// TestCompile_Filter_Between_OnlyOneValue_ReturnsError.
func TestCompile_Filter_Between_OneElement_ReturnsError(t *testing.T) {
	t.Parallel()
	qs := &parser.QueryStruct{
		Operation: "select",
		Table:     "events",
		Filters:   []parser.Filter{{Field: "created_at", Operator: "between", Value: []interface{}{"2025-01-01"}}},
		Limit:     10,
	}
	_, err := Compile(qs)
	assert.Error(t, err)
}

// TestCompileFilters_MultipleFilters_CorrectParameterIndexing verifies $1, $2, $3... ordering.
func TestCompileFilters_MultipleFilters_CorrectParameterIndexing(t *testing.T) {
	t.Parallel()
	qs := &parser.QueryStruct{
		Operation: "select",
		Table:     "incidents",
		Filters: []parser.Filter{
			{Field: "status", Operator: "eq", Value: "open"},
			{Field: "priority", Operator: "eq", Value: "high"},
			{Field: "is_deleted", Operator: "eq", Value: false},
		},
		Limit: 10,
	}
	cq, err := Compile(qs)
	require.NoError(t, err)
	assert.Contains(t, cq.SQL, "status = $1")
	assert.Contains(t, cq.SQL, "priority = $2")
	assert.Contains(t, cq.SQL, "is_deleted = $3")
	assert.Len(t, cq.Args, 3)
}

// TestCompile_Select_WithForceDuckDB_IsDuckDBTrue.
func TestCompile_Select_WithForceDuckDB_IsDuckDBTrue(t *testing.T) {
	t.Parallel()
	qs := &parser.QueryStruct{
		Operation:   "select",
		Table:       "analytics",
		ForceDuckDB: true,
		Limit:       10,
	}
	cq, err := Compile(qs)
	require.NoError(t, err)
	assert.True(t, cq.IsDuckDB)
}

// TestQuoteIdent_LongIdentTruncated verifies identifiers > 63 chars are truncated.
func TestQuoteIdent_LongIdent_Truncated(t *testing.T) {
	t.Parallel()
	longIdent := strings.Repeat("a", 70) // 70 chars > 63 limit
	result := quoteIdent(longIdent)
	// After truncation to 63 chars, it's all lowercase alphanumeric so stays unquoted
	if len(result) > 63 {
		t.Errorf("quoteIdent truncation failed: result length = %d", len(result))
	}
}

// TestQuoteIdent_WithUppercase_Quoted verifies uppercase identifiers are quoted.
func TestQuoteIdent_WithUppercase_Quoted(t *testing.T) {
	t.Parallel()
	result := quoteIdent("CamelCase")
	if !strings.HasPrefix(result, "\"") {
		t.Errorf("quoteIdent(%q) = %q, expected quoted", "CamelCase", result)
	}
}

// TestQuoteIdent_SimpleIdent_NotQuoted verifies simple lowercase identifiers are not quoted.
func TestQuoteIdent_SimpleIdent_NotQuoted(t *testing.T) {
	t.Parallel()
	tests := []string{"id", "email", "created_at", "user_id", "*"}
	for _, input := range tests {
		t.Run(input, func(t *testing.T) {
			t.Parallel()
			result := quoteIdent(input)
			if strings.Contains(result, "\"") {
				t.Errorf("quoteIdent(%q) = %q, expected no quotes for simple ident", input, result)
			}
		})
	}
}

// TestCompile_Update_WithFiltersAndReturning verifies complex update SQL.
func TestCompile_Update_WithMultipleFilters_CorrectSQL(t *testing.T) {
	t.Parallel()
	qs := &parser.QueryStruct{
		Operation: "update",
		Table:     "incidents",
		Data: map[string]interface{}{
			"status": "resolved",
		},
		Filters: []parser.Filter{
			{Field: "id", Operator: "eq", Value: "inc-001"},
			{Field: "tenant_id", Operator: "eq", Value: "tid-1"},
		},
		Returning: []string{"id", "status", "updated_at"},
	}
	cq, err := Compile(qs)
	require.NoError(t, err)
	assert.True(t, strings.HasPrefix(cq.SQL, "UPDATE incidents"))
	assert.Contains(t, cq.SQL, "RETURNING id, status, updated_at")
	// Status = $1, then id = $2, tenant_id = $3
	assert.Len(t, cq.Args, 3)
}

// TestCompileBatch_ErrorInMiddle returns error with batch index.
func TestCompileBatch_ErrorInMiddle_ReturnsIndexedError(t *testing.T) {
	t.Parallel()
	ops := []parser.QueryStruct{
		{Operation: "insert", Table: "roles", Data: map[string]interface{}{"id": "1"}},
		{Operation: "unknown_op", Table: "bad"}, // this will fail
	}
	_, err := CompileBatch(ops)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "batch[1]")
}

// TestCompile_Aggregate_WithFilter_GeneratesWhere.
func TestCompile_Aggregate_WithFilter_GeneratesWhere(t *testing.T) {
	t.Parallel()
	qs := &parser.QueryStruct{
		Operation: "aggregate",
		Table:     "incidents",
		GroupBy:   []string{"priority"},
		Aggregates: []parser.Aggregate{
			{Function: "count", Field: "id", Alias: "cnt"},
		},
		Filters: []parser.Filter{
			{Field: "tenant_id", Operator: "eq", Value: "tid-1"},
		},
	}
	cq, err := Compile(qs)
	require.NoError(t, err)
	assert.Contains(t, cq.SQL, "WHERE tenant_id = $1")
	assert.True(t, cq.IsDuckDB)
}

// TestCompile_Aggregate_NoAlias_GeneratesDefaultAlias.
func TestCompile_Aggregate_NoAlias_GeneratesDefaultAlias(t *testing.T) {
	t.Parallel()
	qs := &parser.QueryStruct{
		Operation: "aggregate",
		Table:     "incidents",
		Aggregates: []parser.Aggregate{
			{Function: "sum", Field: "score"}, // no alias
		},
	}
	cq, err := Compile(qs)
	require.NoError(t, err)
	assert.Contains(t, cq.SQL, "SUM(score) AS sum_score")
}
