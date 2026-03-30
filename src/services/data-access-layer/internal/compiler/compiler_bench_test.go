//go:build benchmark

// Compiler benchmarks are kept in the internal/compiler package to access the
// internal types directly. Run from the repository root:
//
//	go test -bench=. -benchmem -count=10 -tags=benchmark \
//	  ./services/data-access-layer/internal/compiler/
//
// [traces-to: ALL]
package compiler

import (
	"testing"

	"github.com/motadata/platform/services/data-access-layer/internal/parser"
)

// BenchmarkDALCompiler_SimpleSelect benchmarks a basic SELECT with one filter.
func BenchmarkDALCompiler_SimpleSelect(b *testing.B) {
	qs := &parser.QueryStruct{
		Operation: "select",
		Table:     "incidents",
		Columns:   []string{"id", "title", "status", "priority", "created_at"},
		Filters: []parser.Filter{
			{Field: "tenant_id", Operator: "eq", Value: "tenant-001"},
		},
		Limit: 25,
	}
	b.ResetTimer()
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		_, err := Compile(qs)
		if err != nil {
			b.Fatalf("compile: %v", err)
		}
	}
}

// BenchmarkDALCompiler_ComplexFilter benchmarks SELECT with 5 filter conditions.
func BenchmarkDALCompiler_ComplexFilter(b *testing.B) {
	qs := &parser.QueryStruct{
		Operation: "select",
		Table:     "incidents",
		Columns:   []string{"id", "title", "status", "priority", "assignee_id", "category_id", "created_at", "updated_at"},
		Filters: []parser.Filter{
			{Field: "tenant_id",   Operator: "eq",  Value: "tenant-001"},
			{Field: "status",      Operator: "in",  Value: []interface{}{"open", "in_progress", "pending"}},
			{Field: "priority",    Operator: "in",  Value: []interface{}{"high", "critical"}},
			{Field: "created_at",  Operator: "gte", Value: "2026-01-01T00:00:00Z"},
			{Field: "assignee_id", Operator: "is_not_null"},
		},
		OrderBy: []parser.OrderBy{
			{Field: "priority", Desc: true},
			{Field: "created_at", Desc: true},
		},
		Limit:  50,
		Offset: 0,
	}
	b.ResetTimer()
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		_, err := Compile(qs)
		if err != nil {
			b.Fatalf("compile: %v", err)
		}
	}
}

// BenchmarkDALCompiler_Insert benchmarks INSERT compilation with 10 fields.
func BenchmarkDALCompiler_Insert(b *testing.B) {
	qs := &parser.QueryStruct{
		Operation: "insert",
		Table:     "incidents",
		Data: map[string]interface{}{
			"id":          "inc-001",
			"tenant_id":   "tenant-001",
			"title":       "Test incident",
			"description": "Performance benchmark",
			"status":      "open",
			"priority":    "medium",
			"category_id": "cat-001",
			"assignee_id": "user-001",
			"created_at":  "2026-03-29T16:00:00Z",
			"updated_at":  "2026-03-29T16:00:00Z",
		},
		Returning: []string{"id", "created_at"},
	}
	b.ResetTimer()
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		_, err := Compile(qs)
		if err != nil {
			b.Fatalf("compile: %v", err)
		}
	}
}

// BenchmarkDALCompiler_Update benchmarks UPDATE with 5 SET columns + 1 filter.
func BenchmarkDALCompiler_Update(b *testing.B) {
	qs := &parser.QueryStruct{
		Operation: "update",
		Table:     "incidents",
		Data: map[string]interface{}{
			"status":      "in_progress",
			"assignee_id": "user-002",
			"updated_at":  "2026-03-29T17:00:00Z",
			"priority":    "high",
			"version":     2,
		},
		Filters: []parser.Filter{
			{Field: "id",        Operator: "eq", Value: "inc-001"},
			{Field: "tenant_id", Operator: "eq", Value: "tenant-001"},
		},
		Returning: []string{"id", "updated_at"},
	}
	b.ResetTimer()
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		_, err := Compile(qs)
		if err != nil {
			b.Fatalf("compile: %v", err)
		}
	}
}

// BenchmarkDALCompiler_Delete benchmarks DELETE compilation.
func BenchmarkDALCompiler_Delete(b *testing.B) {
	qs := &parser.QueryStruct{
		Operation: "delete",
		Table:     "incidents",
		Filters: []parser.Filter{
			{Field: "id",        Operator: "eq", Value: "inc-001"},
			{Field: "tenant_id", Operator: "eq", Value: "tenant-001"},
		},
	}
	b.ResetTimer()
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		_, err := Compile(qs)
		if err != nil {
			b.Fatalf("compile: %v", err)
		}
	}
}

// BenchmarkDALCompiler_Aggregate benchmarks aggregate query (DuckDB path).
func BenchmarkDALCompiler_Aggregate(b *testing.B) {
	qs := &parser.QueryStruct{
		Operation: "aggregate",
		Table:     "incidents",
		Filters: []parser.Filter{
			{Field: "tenant_id", Operator: "eq", Value: "tenant-001"},
		},
		GroupBy: []string{"status", "priority"},
		Aggregates: []parser.Aggregate{
			{Function: "COUNT", Field: "id",         Alias: "incident_count"},
			{Function: "MAX",   Field: "created_at", Alias: "latest_created"},
		},
		ForceDuckDB: true,
	}
	b.ResetTimer()
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		_, err := Compile(qs)
		if err != nil {
			b.Fatalf("compile: %v", err)
		}
	}
}

// BenchmarkDALCompiler_CompileBatch benchmarks batch compilation of 5 queries.
func BenchmarkDALCompiler_CompileBatch(b *testing.B) {
	ops := []parser.QueryStruct{
		{
			Operation: "insert",
			Table:     "incidents",
			Data:      map[string]interface{}{"id": "inc-batch-001", "tenant_id": "t1", "title": "Inc 1", "status": "open"},
			Returning: []string{"id"},
		},
		{
			Operation: "insert",
			Table:     "incident_audit",
			Data:      map[string]interface{}{"id": "audit-001", "incident_id": "inc-batch-001", "tenant_id": "t1", "action": "created"},
		},
		{
			Operation: "select",
			Table:     "sla_targets",
			Filters:   []parser.Filter{{Field: "tenant_id", Operator: "eq", Value: "t1"}},
			Limit:     1,
		},
		{
			Operation: "update",
			Table:     "incidents",
			Data:      map[string]interface{}{"sla_target_id": "sla-001"},
			Filters:   []parser.Filter{{Field: "id", Operator: "eq", Value: "inc-batch-001"}},
		},
		{
			Operation: "select",
			Table:     "incidents",
			Columns:   []string{"id", "title", "sla_target_id"},
			Filters:   []parser.Filter{{Field: "id", Operator: "eq", Value: "inc-batch-001"}},
			Limit:     1,
		},
	}
	b.ResetTimer()
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		_, err := CompileBatch(ops)
		if err != nil {
			b.Fatalf("compile batch: %v", err)
		}
	}
}

// BenchmarkDALCompiler_SimpleSelect_Parallel benchmarks concurrent compilation.
func BenchmarkDALCompiler_SimpleSelect_Parallel(b *testing.B) {
	qs := &parser.QueryStruct{
		Operation: "select",
		Table:     "incidents",
		Columns:   []string{"id", "title", "status"},
		Filters:   []parser.Filter{{Field: "tenant_id", Operator: "eq", Value: "tenant-001"}},
		Limit:     10,
	}
	b.ResetTimer()
	b.ReportAllocs()
	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			_, err := Compile(qs)
			if err != nil {
				b.Errorf("compile: %v", err)
			}
		}
	})
}
