// Package compiler — mutation-kill tests for QueryStruct → SQL compilation.
// Each test is designed to catch a specific surviving mutant in compiler.go.
// [traces-to: ALL]
package compiler

import (
	"strings"
	"testing"

	"github.com/motadata/platform/services/data-access-layer/internal/parser"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// ---------------------------------------------------------------------------
// EnforcePagination boundary mutants
// ---------------------------------------------------------------------------

// TestEnforcePagination_MutationKill_LimitExactlyZeroBecomesDefault kills <=0 → <0 mutant.
func TestEnforcePagination_MutationKill_LimitExactlyZeroBecomesDefault(t *testing.T) {
	t.Parallel()
	qs := &parser.QueryStruct{Limit: 0}
	EnforcePagination(qs)
	assert.Equal(t, 100, qs.Limit,
		"limit=0 must be replaced with default 100 (kills Limit <= 0 → Limit < 0 mutant)")
}

// TestEnforcePagination_MutationKill_NegativeLimitBecomesDefault kills remove-negative-check mutant.
func TestEnforcePagination_MutationKill_NegativeLimitBecomesDefault(t *testing.T) {
	t.Parallel()
	qs := &parser.QueryStruct{Limit: -1}
	EnforcePagination(qs)
	assert.Equal(t, 100, qs.Limit,
		"negative limit must also be replaced with 100")
}

// TestEnforcePagination_MutationKill_LimitExactly1000IsUnchanged kills >1000 → >=1000 mutant.
func TestEnforcePagination_MutationKill_LimitExactly1000IsUnchanged(t *testing.T) {
	t.Parallel()
	qs := &parser.QueryStruct{Limit: 1000}
	EnforcePagination(qs)
	assert.Equal(t, 1000, qs.Limit,
		"limit=1000 must remain 1000 (kills > 1000 → >= 1000 mutant)")
}

// TestEnforcePagination_MutationKill_LimitExactly1001IsCapped kills the cap boundary.
func TestEnforcePagination_MutationKill_LimitExactly1001IsCapped(t *testing.T) {
	t.Parallel()
	qs := &parser.QueryStruct{Limit: 1001}
	EnforcePagination(qs)
	assert.Equal(t, 1000, qs.Limit,
		"limit=1001 must be capped at 1000")
}

// ---------------------------------------------------------------------------
// compileDelete safety guard mutations
// ---------------------------------------------------------------------------

// TestCompile_Delete_MutationKill_RequiresFilters kills mutant removing empty-filter check.
func TestCompile_Delete_MutationKill_RequiresFilters(t *testing.T) {
	t.Parallel()
	qs := &parser.QueryStruct{
		Operation: "delete",
		Table:     "sessions",
		Filters:   []parser.Filter{}, // empty — must be rejected
	}
	_, err := Compile(qs)
	require.Error(t, err,
		"delete with no filters must be rejected (mass-deletion safety guard)")
	assert.Contains(t, strings.ToLower(err.Error()), "filter",
		"error must mention filter/safety guard")
}

// TestCompile_Delete_MutationKill_SingleFilterAccepted kills mutant requiring >1 filter.
func TestCompile_Delete_MutationKill_SingleFilterAccepted(t *testing.T) {
	t.Parallel()
	qs := &parser.QueryStruct{
		Operation: "delete",
		Table:     "sessions",
		Filters:   []parser.Filter{{Field: "id", Operator: "eq", Value: "x"}},
	}
	cq, err := Compile(qs)
	require.NoError(t, err, "delete with 1 filter must succeed")
	assert.Contains(t, cq.SQL, "WHERE id = $1")
}

// ---------------------------------------------------------------------------
// compileSelect DuckDB routing mutations
// ---------------------------------------------------------------------------

// TestCompile_Select_MutationKill_ForceDuckDBFlag kills mutant removing ForceDuckDB check.
func TestCompile_Select_MutationKill_ForceDuckDBFlag(t *testing.T) {
	t.Parallel()
	qs := &parser.QueryStruct{
		Operation:   "select",
		Table:       "reports",
		ForceDuckDB: true,
		Limit:       10,
	}
	cq, err := Compile(qs)
	require.NoError(t, err)
	assert.True(t, cq.IsDuckDB,
		"ForceDuckDB=true must set IsDuckDB=true (kills remove-ForceDuckDB mutant)")
}

// TestCompile_Select_MutationKill_NoGroupByNotDuckDB kills OR→AND mutant in IsDuckDB logic.
func TestCompile_Select_MutationKill_NoGroupByNotDuckDB(t *testing.T) {
	t.Parallel()
	qs := &parser.QueryStruct{
		Operation:   "select",
		Table:       "users",
		ForceDuckDB: false,
		GroupBy:     []string{},
		Limit:       10,
	}
	cq, err := Compile(qs)
	require.NoError(t, err)
	assert.False(t, cq.IsDuckDB,
		"no GroupBy and no ForceDuckDB must keep IsDuckDB=false")
}

// TestCompile_Select_MutationKill_GroupBySetsDuckDB kills AND→OR mutant.
func TestCompile_Select_MutationKill_GroupBySetsDuckDB(t *testing.T) {
	t.Parallel()
	qs := &parser.QueryStruct{
		Operation:   "select",
		Table:       "incidents",
		GroupBy:     []string{"status"},
		ForceDuckDB: false,
		Limit:       10,
	}
	cq, err := Compile(qs)
	require.NoError(t, err)
	assert.True(t, cq.IsDuckDB,
		"GroupBy alone must set IsDuckDB=true regardless of ForceDuckDB")
}

// ---------------------------------------------------------------------------
// compileSelect offset boundary mutations
// ---------------------------------------------------------------------------

// TestCompile_Select_MutationKill_ZeroOffsetOmitted kills > 0 → >= 0 mutant.
// When Offset==0, the OFFSET clause must NOT appear in SQL.
func TestCompile_Select_MutationKill_ZeroOffsetOmitted(t *testing.T) {
	t.Parallel()
	qs := &parser.QueryStruct{
		Operation: "select",
		Table:     "users",
		Limit:     10,
		Offset:    0,
	}
	cq, err := Compile(qs)
	require.NoError(t, err)
	assert.NotContains(t, cq.SQL, "OFFSET",
		"OFFSET clause must not appear when offset=0 (kills > 0 → >= 0 mutant)")
}

// TestCompile_Select_MutationKill_OffsetOneAppears kills remove-offset mutant.
func TestCompile_Select_MutationKill_OffsetOneAppears(t *testing.T) {
	t.Parallel()
	qs := &parser.QueryStruct{
		Operation: "select",
		Table:     "users",
		Limit:     10,
		Offset:    1,
	}
	cq, err := Compile(qs)
	require.NoError(t, err)
	assert.Contains(t, cq.SQL, "OFFSET 1",
		"OFFSET 1 must appear when offset=1")
}

// ---------------------------------------------------------------------------
// compileOrderBy direction mutations
// ---------------------------------------------------------------------------

// TestCompile_OrderBy_MutationKill_DescTrue kills Desc inversion mutant.
func TestCompile_OrderBy_MutationKill_DescTrue(t *testing.T) {
	t.Parallel()
	qs := &parser.QueryStruct{
		Operation: "select",
		Table:     "events",
		OrderBy:   []parser.OrderBy{{Field: "ts", Desc: true}},
		Limit:     5,
	}
	cq, err := Compile(qs)
	require.NoError(t, err)
	assert.Contains(t, cq.SQL, "ts DESC",
		"Desc=true must produce DESC keyword (kills Desc inversion mutant)")
}

// TestCompile_OrderBy_MutationKill_DescFalse kills Desc=false → Desc=true mutant.
func TestCompile_OrderBy_MutationKill_DescFalse(t *testing.T) {
	t.Parallel()
	qs := &parser.QueryStruct{
		Operation: "select",
		Table:     "events",
		OrderBy:   []parser.OrderBy{{Field: "name", Desc: false}},
		Limit:     5,
	}
	cq, err := Compile(qs)
	require.NoError(t, err)
	assert.Contains(t, cq.SQL, "name ASC",
		"Desc=false must produce ASC keyword")
}

// ---------------------------------------------------------------------------
// compileFilter operator boundary mutations
// ---------------------------------------------------------------------------

// TestCompile_Filter_MutationKill_GteVsGt verifies gte produces >= not >.
// Kills: mutant swapping "gte" → ">" instead of ">=".
func TestCompile_Filter_MutationKill_GteVsGt(t *testing.T) {
	t.Parallel()
	qs := &parser.QueryStruct{
		Operation: "select",
		Table:     "orders",
		Filters:   []parser.Filter{{Field: "amount", Operator: "gte", Value: 100}},
		Limit:     10,
	}
	cq, err := Compile(qs)
	require.NoError(t, err)
	assert.Contains(t, cq.SQL, "amount >= $1",
		"gte operator must compile to >= (kills gte→> mutant)")
}

// TestCompile_Filter_MutationKill_LteVsLt verifies lte produces <= not <.
func TestCompile_Filter_MutationKill_LteVsLt(t *testing.T) {
	t.Parallel()
	qs := &parser.QueryStruct{
		Operation: "select",
		Table:     "orders",
		Filters:   []parser.Filter{{Field: "amount", Operator: "lte", Value: 100}},
		Limit:     10,
	}
	cq, err := Compile(qs)
	require.NoError(t, err)
	assert.Contains(t, cq.SQL, "amount <= $1",
		"lte operator must compile to <= (kills lte→< mutant)")
}

// TestCompile_Filter_MutationKill_NeOperator verifies ne produces <>.
// Kills: mutant changing <> to = or != to =.
func TestCompile_Filter_MutationKill_NeOperator(t *testing.T) {
	t.Parallel()
	qs := &parser.QueryStruct{
		Operation: "select",
		Table:     "users",
		Filters:   []parser.Filter{{Field: "status", Operator: "ne", Value: "deleted"}},
		Limit:     10,
	}
	cq, err := Compile(qs)
	require.NoError(t, err)
	assert.Contains(t, cq.SQL, "status <> $1",
		"ne operator must compile to <> (kills ne→= mutant)")
}

// TestCompile_Filter_MutationKill_IsNotNull verifies IS NOT NULL compilation.
// Kills: mutant changing IS NOT NULL to IS NULL.
func TestCompile_Filter_MutationKill_IsNotNull(t *testing.T) {
	t.Parallel()
	qs := &parser.QueryStruct{
		Operation: "select",
		Table:     "users",
		Filters:   []parser.Filter{{Field: "verified_at", Operator: "is_not_null"}},
		Limit:     10,
	}
	cq, err := Compile(qs)
	require.NoError(t, err)
	assert.Contains(t, cq.SQL, "verified_at IS NOT NULL",
		"is_not_null must compile to IS NOT NULL (kills IS NULL mutation)")
	assert.Empty(t, cq.Args, "IS NOT NULL requires no args")
}

// TestCompile_Filter_MutationKill_BetweenArgCount verifies exactly 2 args for BETWEEN.
// Kills: mutant changing paramIdx+2 to paramIdx+1 or paramIdx+3.
func TestCompile_Filter_MutationKill_BetweenArgCount(t *testing.T) {
	t.Parallel()
	qs := &parser.QueryStruct{
		Operation: "select",
		Table:     "events",
		Filters: []parser.Filter{
			{Field: "score", Operator: "between", Value: []interface{}{10, 50}},
		},
		Limit: 10,
	}
	cq, err := Compile(qs)
	require.NoError(t, err)
	assert.Len(t, cq.Args, 2, "BETWEEN must produce exactly 2 args")
	assert.Contains(t, cq.SQL, "BETWEEN $1 AND $2")
}

// TestCompile_Filter_MutationKill_BetweenRequiresTwoElements verifies validation.
func TestCompile_Filter_MutationKill_BetweenRequiresTwoElements(t *testing.T) {
	t.Parallel()
	// 1 element — must fail
	qs1 := &parser.QueryStruct{
		Operation: "select", Table: "x",
		Filters: []parser.Filter{{Field: "f", Operator: "between", Value: []interface{}{1}}},
		Limit:   10,
	}
	_, err := Compile(qs1)
	assert.Error(t, err, "BETWEEN with 1 element must return error")

	// 3 elements — must fail
	qs3 := &parser.QueryStruct{
		Operation: "select", Table: "x",
		Filters: []parser.Filter{{Field: "f", Operator: "between", Value: []interface{}{1, 2, 3}}},
		Limit:   10,
	}
	_, err = Compile(qs3)
	assert.Error(t, err, "BETWEEN with 3 elements must return error")
}

// ---------------------------------------------------------------------------
// quoteIdent identifier length mutations
// ---------------------------------------------------------------------------

// TestQuoteIdent_MutationKill_MaxLen63Truncation kills > 63 → >= 63 mutant.
// Verifies identifiers longer than 63 chars are truncated.
func TestQuoteIdent_MutationKill_MaxLen63Truncation(t *testing.T) {
	t.Parallel()
	// 63 chars — must NOT be truncated
	ident63 := strings.Repeat("a", 63)
	qs63 := &parser.QueryStruct{
		Operation: "select", Table: ident63, Limit: 10,
	}
	cq63, err := Compile(qs63)
	require.NoError(t, err)
	assert.Contains(t, cq63.SQL, ident63,
		"63-char identifier must not be truncated (kills > 63 → >= 63 mutant)")

	// 64 chars — must be truncated to 63
	ident64 := strings.Repeat("b", 64)
	qs64 := &parser.QueryStruct{
		Operation: "select", Table: ident64, Limit: 10,
	}
	cq64, err := Compile(qs64)
	require.NoError(t, err)
	assert.NotContains(t, cq64.SQL, ident64,
		"64-char identifier must be truncated")
	assert.Contains(t, cq64.SQL, strings.Repeat("b", 63),
		"truncated identifier must be first 63 chars")
}

// ---------------------------------------------------------------------------
// compileAggregate validations
// ---------------------------------------------------------------------------

// TestCompile_Aggregate_MutationKill_DisallowedFunctions kills allowlist bypass mutant.
func TestCompile_Aggregate_MutationKill_DisallowedFunctions(t *testing.T) {
	t.Parallel()
	disallowed := []string{"RANDOM", "NOW", "PG_SLEEP", "EXTRACT", "UPPER"}
	for _, fn := range disallowed {
		fn := fn
		t.Run(fn, func(t *testing.T) {
			t.Parallel()
			qs := &parser.QueryStruct{
				Operation:  "aggregate",
				Table:      "t",
				Aggregates: []parser.Aggregate{{Function: fn, Field: "id"}},
			}
			_, err := Compile(qs)
			assert.Error(t, err,
				"disallowed aggregate function %q must return error", fn)
		})
	}
}

// TestCompile_Aggregate_MutationKill_AllAllowedFunctions kills remove-allowlist mutant.
func TestCompile_Aggregate_MutationKill_AllAllowedFunctions(t *testing.T) {
	t.Parallel()
	allowed := []string{"COUNT", "SUM", "AVG", "MIN", "MAX"}
	for _, fn := range allowed {
		fn := fn
		t.Run(fn, func(t *testing.T) {
			t.Parallel()
			qs := &parser.QueryStruct{
				Operation:  "aggregate",
				Table:      "incidents",
				Aggregates: []parser.Aggregate{{Function: strings.ToLower(fn), Field: "id", Alias: "result"}},
			}
			cq, err := Compile(qs)
			require.NoError(t, err, "allowed aggregate function %q must succeed", fn)
			assert.Contains(t, cq.SQL, fn+"(id)",
				"SQL must contain the aggregate function")
			assert.True(t, cq.IsDuckDB, "aggregate must always route to DuckDB")
		})
	}
}

// TestCompile_Aggregate_MutationKill_AlwaysDuckDB kills IsDuckDB=false mutant.
func TestCompile_Aggregate_MutationKill_AlwaysDuckDB(t *testing.T) {
	t.Parallel()
	qs := &parser.QueryStruct{
		Operation:  "aggregate",
		Table:      "t",
		Aggregates: []parser.Aggregate{{Function: "count", Field: "id"}},
	}
	cq, err := Compile(qs)
	require.NoError(t, err)
	assert.True(t, cq.IsDuckDB,
		"aggregate operation must always set IsDuckDB=true (kills IsDuckDB=false mutant)")
}

// ---------------------------------------------------------------------------
// CompileBatch error propagation mutation
// ---------------------------------------------------------------------------

// TestCompileBatch_MutationKill_StopsOnFirstError kills continue-on-error mutant.
func TestCompileBatch_MutationKill_StopsOnFirstError(t *testing.T) {
	t.Parallel()
	ops := []parser.QueryStruct{
		{Operation: "insert", Table: "a", Data: map[string]interface{}{"k": "v"}},
		{Operation: "invalid_op", Table: "b"},   // this will fail
		{Operation: "insert", Table: "c", Data: map[string]interface{}{"k": "v"}},
	}
	result, err := CompileBatch(ops)
	assert.Error(t, err, "batch must return error when any item fails")
	assert.Nil(t, result,
		"batch must return nil results when an error occurs (kills partial-return mutant)")
}

// TestCompileBatch_MutationKill_EmptyBatch kills len==0 edge case.
func TestCompileBatch_MutationKill_EmptyBatch(t *testing.T) {
	t.Parallel()
	result, err := CompileBatch([]parser.QueryStruct{})
	require.NoError(t, err, "empty batch must succeed")
	assert.Empty(t, result, "empty batch must return empty results")
}
