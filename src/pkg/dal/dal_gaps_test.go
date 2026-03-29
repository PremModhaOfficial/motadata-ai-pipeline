// Gap-filling unit tests for pkg/dal (builder and types).
// Covers: NewAggregate, WithLimit, WithOffset, WithGroupBy,
// Filter/OrderBy/Aggregate MsgPack round-trips, BatchResult, edge cases.
// [traces-to: ALL]
package dal

import (
	"testing"

	"github.com/vmihailenco/msgpack/v5"
)

// TestNewAggregate_SetsForceDuckDB verifies aggregate queries route to DuckDB.
func TestNewAggregate_SetsForceDuckDB(t *testing.T) {
	t.Parallel()
	qs := NewAggregate("incidents",
		Aggregate{Function: "count", Field: "id", Alias: "cnt"},
		Aggregate{Function: "avg", Field: "score", Alias: "avg_score"},
	)
	if qs.Operation != "aggregate" {
		t.Errorf("Operation = %q, want aggregate", qs.Operation)
	}
	if !qs.ForceDuckDB {
		t.Error("ForceDuckDB should be true for aggregate")
	}
	if len(qs.Aggregates) != 2 {
		t.Errorf("Aggregates count = %d, want 2", len(qs.Aggregates))
	}
}

// TestWithLimit_SetsDirectly verifies WithLimit overrides Page-capped limit.
func TestWithLimit_SetsDirectly(t *testing.T) {
	t.Parallel()
	qs := NewSelect("t").WithLimit(500)
	if qs.Limit != 500 {
		t.Errorf("Limit = %d, want 500", qs.Limit)
	}
}

// TestWithOffset_SetsDirectly verifies WithOffset works independently of Page.
func TestWithOffset_SetsDirectly(t *testing.T) {
	t.Parallel()
	qs := NewSelect("t").WithOffset(250)
	if qs.Offset != 250 {
		t.Errorf("Offset = %d, want 250", qs.Offset)
	}
}

// TestWithGroupBy_SetsGroupByColumns verifies GROUP BY columns are stored.
func TestWithGroupBy_SetsGroupByColumns(t *testing.T) {
	t.Parallel()
	qs := NewSelect("incidents", "status").WithGroupBy("status", "priority")
	if len(qs.GroupBy) != 2 {
		t.Fatalf("GroupBy count = %d, want 2", len(qs.GroupBy))
	}
	if qs.GroupBy[0] != "status" {
		t.Errorf("GroupBy[0] = %q, want status", qs.GroupBy[0])
	}
	if qs.GroupBy[1] != "priority" {
		t.Errorf("GroupBy[1] = %q, want priority", qs.GroupBy[1])
	}
}

// TestQueryStruct_Page_EdgeCases covers boundary page/pageSize values.
func TestQueryStruct_Page_EdgeCases(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name       string
		page       int
		pageSize   int
		wantLimit  int
		wantOffset int
	}{
		{"negative page becomes 1", -5, 10, 10, 0},
		{"pageSize 101 caps at 100", 1, 101, 100, 0},
		{"pageSize 99 stays", 1, 99, 99, 0},
		{"page 3 pageSize 10", 3, 10, 10, 20},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			qs := NewSelect("t").Page(tt.page, tt.pageSize)
			if qs.Limit != tt.wantLimit {
				t.Errorf("Limit = %d, want %d", qs.Limit, tt.wantLimit)
			}
			if qs.Offset != tt.wantOffset {
				t.Errorf("Offset = %d, want %d", qs.Offset, tt.wantOffset)
			}
		})
	}
}

// TestOrderBy_MsgPackRoundTrip verifies OrderBy is correctly encoded/decoded.
func TestOrderBy_MsgPackRoundTrip(t *testing.T) {
	t.Parallel()
	ob := OrderBy{Field: "created_at", Desc: true}
	data, err := msgpack.Marshal(ob)
	if err != nil {
		t.Fatalf("Marshal error: %v", err)
	}
	var decoded OrderBy
	if err := msgpack.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("Unmarshal error: %v", err)
	}
	if decoded.Field != "created_at" || !decoded.Desc {
		t.Errorf("round-trip failed: %+v", decoded)
	}
}

// TestAggregate_MsgPackRoundTrip verifies Aggregate is correctly encoded/decoded.
func TestAggregate_MsgPackRoundTrip(t *testing.T) {
	t.Parallel()
	agg := Aggregate{Function: "count", Field: "id", Alias: "cnt"}
	data, err := msgpack.Marshal(agg)
	if err != nil {
		t.Fatalf("Marshal error: %v", err)
	}
	var decoded Aggregate
	if err := msgpack.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("Unmarshal error: %v", err)
	}
	if decoded.Function != "count" || decoded.Field != "id" || decoded.Alias != "cnt" {
		t.Errorf("round-trip failed: %+v", decoded)
	}
}

// TestBatchResult_MsgPackRoundTrip verifies BatchResult round-trips correctly.
func TestBatchResult_MsgPackRoundTrip(t *testing.T) {
	t.Parallel()
	br := BatchResult{
		Results: []Result{
			{Columns: []string{"id"}, Rows: [][]interface{}{{"1"}}, Total: 1},
			{Columns: []string{"name"}, Rows: [][]interface{}{{"alice"}}, Total: 1},
		},
	}
	data, err := msgpack.Marshal(br)
	if err != nil {
		t.Fatalf("Marshal error: %v", err)
	}
	var decoded BatchResult
	if err := msgpack.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("Unmarshal error: %v", err)
	}
	if len(decoded.Results) != 2 {
		t.Errorf("Results count = %d, want 2", len(decoded.Results))
	}
	if decoded.Results[0].Total != 1 {
		t.Errorf("Results[0].Total = %d, want 1", decoded.Results[0].Total)
	}
}

// TestQueryStruct_MultipleFilters verifies chaining multiple Where calls.
func TestQueryStruct_MultipleFilters_ChainedWhere(t *testing.T) {
	t.Parallel()
	qs := NewSelect("users", "id").
		Where("status", "eq", "active").
		Where("is_deleted", "eq", false).
		Where("age", "gt", 18)
	if len(qs.Filters) != 3 {
		t.Fatalf("Filters count = %d, want 3", len(qs.Filters))
	}
	if qs.Filters[2].Operator != "gt" {
		t.Errorf("Filters[2].Operator = %q, want gt", qs.Filters[2].Operator)
	}
}

// TestNewSoftDelete_SetsCorrectFields verifies soft delete sets is_deleted and deleted_at.
func TestNewSoftDelete_SetsCorrectFields(t *testing.T) {
	t.Parallel()
	qs := NewSoftDelete("incidents")
	if qs.Operation != "update" {
		t.Errorf("Operation = %q, want update", qs.Operation)
	}
	if qs.Table != "incidents" {
		t.Errorf("Table = %q, want incidents", qs.Table)
	}
	if _, ok := qs.Data["is_deleted"]; !ok {
		t.Error("expected is_deleted field in data")
	}
	if _, ok := qs.Data["deleted_at"]; !ok {
		t.Error("expected deleted_at field in data")
	}
	if qs.Data["is_deleted"] != true {
		t.Errorf("is_deleted = %v, want true", qs.Data["is_deleted"])
	}
}

// TestQueryStruct_WithReturning_MultipleColumns verifies multiple RETURNING columns.
func TestQueryStruct_WithReturning_MultipleColumns(t *testing.T) {
	t.Parallel()
	qs := NewInsert("users", map[string]interface{}{"email": "a@b.com"}).
		WithReturning("id", "email", "created_at")
	if len(qs.Returning) != 3 {
		t.Errorf("Returning count = %d, want 3", len(qs.Returning))
	}
	if qs.Returning[0] != "id" {
		t.Errorf("Returning[0] = %q, want id", qs.Returning[0])
	}
}

// TestFilter_VariousOperators_MsgPackRoundTrip verifies all operator types survive serialization.
func TestFilter_VariousOperators_MsgPackRoundTrip(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name     string
		filter   Filter
	}{
		{"eq filter", Filter{Field: "status", Operator: "eq", Value: "active"}},
		{"gt filter", Filter{Field: "age", Operator: "gt", Value: 18}},
		{"in filter", Filter{Field: "id", Operator: "in", Value: []interface{}{"a", "b"}}},
		{"is_null filter", Filter{Field: "deleted_at", Operator: "is_null", Value: nil}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			data, err := msgpack.Marshal(tt.filter)
			if err != nil {
				t.Fatalf("Marshal error: %v", err)
			}
			var decoded Filter
			if err := msgpack.Unmarshal(data, &decoded); err != nil {
				t.Fatalf("Unmarshal error: %v", err)
			}
			if decoded.Field != tt.filter.Field {
				t.Errorf("Field = %q, want %q", decoded.Field, tt.filter.Field)
			}
			if decoded.Operator != tt.filter.Operator {
				t.Errorf("Operator = %q, want %q", decoded.Operator, tt.filter.Operator)
			}
		})
	}
}

// TestNewSelect_NoColumns produces SELECT * when no columns specified.
func TestNewSelect_NoColumns_StarSelect(t *testing.T) {
	t.Parallel()
	qs := NewSelect("users")
	if len(qs.Columns) != 0 {
		t.Errorf("Columns count = %d, want 0 (no columns = *)", len(qs.Columns))
	}
}

// TestDefaultTimeout is the expected 30s default.
func TestDefaultTimeout_Is30Seconds(t *testing.T) {
	t.Parallel()
	c := NewClient(nil)
	if c.timeout != DefaultTimeout {
		t.Errorf("timeout = %v, want %v", c.timeout, DefaultTimeout)
	}
}
