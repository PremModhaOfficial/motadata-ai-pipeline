// Package performance contains benchmark tests for critical paths.
// [traces-to: US-INC-01.1.01, US-INC-05.2.05]
package performance

import (
	"encoding/json"
	"testing"
	"time"

	dalclient "github.com/motadata/platform/pkg/dal"
	natspkg "github.com/motadata/platform/pkg/nats"
	"github.com/motadata/platform/pkg/tenant"
)

// BenchmarkQueryStruct_Marshal measures JSON serialization of QueryStruct.
func BenchmarkQueryStruct_Marshal(b *testing.B) {
	qs := dalclient.QueryStruct{
		Operation: "select",
		Table:     "incidents",
		Columns:   []interface{}{"id", "title", "status", "priority", "assignee_id", "created_at"},
		Where: &dalclient.WhereClause{
			And: []dalclient.Condition{
				{Field: "status", Op: "eq", Value: "open"},
				{Field: "deleted_at", Op: "is_null"},
				{Field: "priority", Op: "eq", Value: "high"},
			},
		},
		OrderBy: []dalclient.OrderSpec{{Field: "created_at", Desc: true}},
		Limit:   20,
		Offset:  0,
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = json.Marshal(qs)
	}
}

// BenchmarkQueryStruct_Unmarshal measures JSON deserialization of QueryStruct.
func BenchmarkQueryStruct_Unmarshal(b *testing.B) {
	data := []byte(`{"operation":"select","table":"incidents","columns":["id","title","status"],"where":{"and":[{"field":"status","op":"eq","value":"open"}]},"limit":20}`)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		var qs dalclient.QueryStruct
		_ = json.Unmarshal(data, &qs)
	}
}

// BenchmarkSubjectBuild measures NATS subject construction.
func BenchmarkSubjectBuild(b *testing.B) {
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = natspkg.Subject("t_00000001", "incident-core", "incident", "request", "create")
	}
}

// BenchmarkSchemaDerivation measures tenant schema name generation.
func BenchmarkSchemaDerivation(b *testing.B) {
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = tenant.SchemaFromTenantID("a1b2c3d4-e5f6-7890-abcd-ef1234567890")
	}
}

// BenchmarkNATSRequestPayload_Build measures request payload construction.
func BenchmarkNATSRequestPayload_Build(b *testing.B) {
	body := map[string]interface{}{
		"title":       "Benchmark Incident",
		"description": "Performance test incident for benchmarking",
		"priority":    "medium",
		"status":      "open",
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		bodyBytes, _ := json.Marshal(body)
		req := map[string]interface{}{
			"body":         json.RawMessage(bodyBytes),
			"path_params":  map[string]string{},
			"query_params": map[string]string{},
		}
		_, _ = json.Marshal(req)
	}
}

// BenchmarkDALResult_ColumnarAccess measures columnar data access pattern.
func BenchmarkDALResult_ColumnarAccess(b *testing.B) {
	// Simulate a 100-row result with 10 columns
	cols := []string{"id", "tenant_id", "title", "description", "status", "priority", "assignee_id", "reporter_id", "created_at", "updated_at"}
	data := make([][]interface{}, len(cols))
	for c := range cols {
		colData := make([]interface{}, 100)
		for r := 0; r < 100; r++ {
			colData[r] = "value"
		}
		data[c] = colData
	}
	result := &dalclient.Result{Columns: cols, Data: data, Total: 100}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		for row := 0; row < int(result.Total); row++ {
			for col := 0; col < len(result.Columns); col++ {
				_ = result.Data[col][row]
			}
		}
	}
}

// BenchmarkBusinessHoursCalculation measures SLA elapsed time calculation.
func BenchmarkBusinessHoursCalculation(b *testing.B) {
	// Simple 24/7 calculation
	start := time.Date(2026, 3, 27, 10, 0, 0, 0, time.UTC)
	end := time.Date(2026, 3, 28, 10, 0, 0, 0, time.UTC)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = int(end.Sub(start).Minutes())
	}
}

// BenchmarkTenantContextInjection measures context value propagation.
func BenchmarkTenantContextInjection(b *testing.B) {
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		ctx := tenant.WithTenantID(nil, "t_00000001")
		ctx = tenant.WithUserID(ctx, "user-001")
		ctx = tenant.WithRequestID(ctx, "req-001")
		_, _ = tenant.FromContext(ctx)
	}
}
