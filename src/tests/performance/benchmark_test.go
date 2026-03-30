//go:build benchmark

// Package performance contains Go benchmarks for hot-path functions.
//
// Run with:
//
//	go test -bench=. -benchmem -count=10 -tags=benchmark ./tests/performance/
//
// Benchmark targets:
//   - DAL QueryStruct MsgPack encode/decode round-trip (wire format, not internal compiler)
//   - MsgPack payloads: small (10 fields), large (100 fields), columnar (50 rows x 8 cols)
//   - JWT token parse (dev-mode, no JWKS network call)
//   - Tenant schema derivation (SHA-256 + hex)
//   - L1 freecache: hit, miss, set, parallel
//   - Cache key building
//
// NOTE: DAL internal/compiler is an internal package and cannot be imported from tests/.
// Compiler benchmarks are co-located in the DAL service package at:
//   src/services/data-access-layer/internal/compiler/compiler_bench_test.go
//
// [traces-to: ALL]
package performance

import (
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/coocood/freecache"
	"github.com/vmihailenco/msgpack/v5"

	"github.com/motadata/platform/pkg/cache"
	"github.com/motadata/platform/pkg/dal"
)

// ============================================================================
// DAL QueryStruct MsgPack Round-Trip Benchmarks
// (Compiler benchmarks live in compiler_bench_test.go — internal package)
// ============================================================================

// BenchmarkQueryStructMsgPack_SimpleSelect benchmarks encoding a simple SELECT QueryStruct.
func BenchmarkQueryStructMsgPack_SimpleSelect(b *testing.B) {
	qs := dal.QueryStruct{
		Operation: "select",
		Table:     "incidents",
		Columns:   []string{"id", "title", "status", "priority", "created_at"},
		Filters: []dal.Filter{
			{Field: "tenant_id", Operator: "eq", Value: "tenant-001"},
		},
		Limit: 25,
	}
	b.ResetTimer()
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		data, err := msgpack.Marshal(qs)
		if err != nil {
			b.Fatalf("encode: %v", err)
		}
		var out dal.QueryStruct
		if err := msgpack.Unmarshal(data, &out); err != nil {
			b.Fatalf("decode: %v", err)
		}
	}
}

// BenchmarkQueryStructMsgPack_ComplexFilter benchmarks encoding a multi-condition QueryStruct.
func BenchmarkQueryStructMsgPack_ComplexFilter(b *testing.B) {
	qs := dal.QueryStruct{
		Operation: "select",
		Table:     "incidents",
		Columns:   []string{"id", "title", "status", "priority", "assignee_id", "category_id", "created_at", "updated_at"},
		Filters: []dal.Filter{
			{Field: "tenant_id",   Operator: "eq",  Value: "tenant-001"},
			{Field: "status",      Operator: "in",  Value: []interface{}{"open", "in_progress", "pending"}},
			{Field: "priority",    Operator: "in",  Value: []interface{}{"high", "critical"}},
			{Field: "created_at",  Operator: "gte", Value: "2026-01-01T00:00:00Z"},
			{Field: "assignee_id", Operator: "is_not_null"},
		},
		OrderByList: []dal.OrderBy{
			{Field: "priority", Desc: true},
			{Field: "created_at", Desc: true},
		},
		Limit:  50,
		Offset: 0,
	}
	b.ResetTimer()
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		data, err := msgpack.Marshal(qs)
		if err != nil {
			b.Fatalf("encode: %v", err)
		}
		var out dal.QueryStruct
		if err := msgpack.Unmarshal(data, &out); err != nil {
			b.Fatalf("decode: %v", err)
		}
	}
}

// ============================================================================
// MsgPack Encoding Benchmarks
// ============================================================================

// smallPayload is a representative small entity (10 fields).
type smallPayload struct {
	ID        string    `msgpack:"id"`
	TenantID  string    `msgpack:"tenant_id"`
	Title     string    `msgpack:"title"`
	Status    string    `msgpack:"status"`
	Priority  string    `msgpack:"priority"`
	CreatedAt time.Time `msgpack:"created_at"`
	UpdatedAt time.Time `msgpack:"updated_at"`
	AuthorID  string    `msgpack:"author_id"`
	Tags      []string  `msgpack:"tags"`
	Version   int       `msgpack:"version"`
}

// BenchmarkMsgPackEncode_SmallPayload benchmarks encoding a 10-field struct.
func BenchmarkMsgPackEncode_SmallPayload(b *testing.B) {
	payload := smallPayload{
		ID:        "inc-001",
		TenantID:  "tenant-001",
		Title:     "Performance benchmark incident",
		Status:    "open",
		Priority:  "high",
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		AuthorID:  "user-001",
		Tags:      []string{"perf", "benchmark"},
		Version:   1,
	}
	b.ResetTimer()
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		_, err := msgpack.Marshal(payload)
		if err != nil {
			b.Fatalf("encode error: %v", err)
		}
	}
}

// BenchmarkMsgPackEncode_LargePayload benchmarks encoding a 100-field map.
func BenchmarkMsgPackEncode_LargePayload(b *testing.B) {
	payload := make(map[string]interface{}, 100)
	for i := 0; i < 100; i++ {
		payload[fmt.Sprintf("field_%03d", i)] = fmt.Sprintf("value_%03d", i)
	}
	b.ResetTimer()
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		_, err := msgpack.Marshal(payload)
		if err != nil {
			b.Fatalf("encode error: %v", err)
		}
	}
}

// BenchmarkMsgPackDecode_SmallPayload benchmarks decoding a 10-field struct.
func BenchmarkMsgPackDecode_SmallPayload(b *testing.B) {
	payload := smallPayload{
		ID: "inc-001", TenantID: "tenant-001", Title: "benchmark",
		Status: "open", Priority: "high",
		CreatedAt: time.Now(), UpdatedAt: time.Now(),
		AuthorID: "user-001", Tags: []string{"a", "b"}, Version: 1,
	}
	data, err := msgpack.Marshal(payload)
	if err != nil {
		b.Fatalf("setup encode error: %v", err)
	}
	b.ResetTimer()
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		var out smallPayload
		if err := msgpack.Unmarshal(data, &out); err != nil {
			b.Fatalf("decode error: %v", err)
		}
	}
}

// columnarResult mirrors the DAL EncodeColumnar output format.
type columnarResult struct {
	Columns []string        `msgpack:"columns"`
	Rows    [][]interface{} `msgpack:"rows"`
	Total   int             `msgpack:"total"`
}

// BenchmarkMsgPackColumnarEncode benchmarks column-oriented MsgPack encoding.
// Simulates what DAL's encoding.EncodeColumnar produces (50 rows x 8 columns).
func BenchmarkMsgPackColumnarEncode(b *testing.B) {
	columns := []string{"id", "tenant_id", "title", "status", "priority", "assignee_id", "created_at", "updated_at"}
	rows := make([][]interface{}, 50)
	for i := range rows {
		rows[i] = []interface{}{
			fmt.Sprintf("inc-%03d", i),
			"tenant-001",
			fmt.Sprintf("Incident %d", i),
			"open",
			"medium",
			"user-001",
			"2026-03-29T16:00:00Z",
			"2026-03-29T16:00:00Z",
		}
	}
	result := columnarResult{Columns: columns, Rows: rows, Total: 50}

	b.ResetTimer()
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		_, err := msgpack.Marshal(result)
		if err != nil {
			b.Fatalf("encode error: %v", err)
		}
	}
}

// BenchmarkMsgPackColumnarDecode benchmarks decoding a column-oriented DAL result.
func BenchmarkMsgPackColumnarDecode(b *testing.B) {
	columns := []string{"id", "tenant_id", "title", "status", "priority", "created_at"}
	rows := make([][]interface{}, 50)
	for i := range rows {
		rows[i] = []interface{}{
			fmt.Sprintf("inc-%03d", i), "tenant-001",
			fmt.Sprintf("Incident %d", i), "open", "medium", "2026-03-29T16:00:00Z",
		}
	}
	encoded, err := msgpack.Marshal(columnarResult{Columns: columns, Rows: rows, Total: 50})
	if err != nil {
		b.Fatalf("setup encode error: %v", err)
	}

	b.ResetTimer()
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		var out columnarResult
		if err := msgpack.Unmarshal(encoded, &out); err != nil {
			b.Fatalf("decode error: %v", err)
		}
	}
}

// ============================================================================
// JWT Token Parse Benchmarks (dev-mode — no network call)
// ============================================================================

// BenchmarkJWTValidation benchmarks JWT token segment parsing overhead.
// Benchmarks the base64url decode of header + payload segments.
// Full RS256 verification (JWKS) is benchmarked separately in integration tests.
func BenchmarkJWTValidation(b *testing.B) {
	// A structurally valid JWT token (header.payload.signature)
	const devToken = "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9." +
		"eyJzdWIiOiJ1c2VyLTAwMSIsInVzZXJfaWQiOiJ1c2VyLTAwMSIsInRlbmFudF9pZCI6InRlbmFudC0wMDEiLCJlbWFpbCI6InBlcmZAdGVzdC5jb20iLCJyb2xlcyI6WyJhZG1pbiJdLCJpYXQiOjE3NDMwMDAwMDB9." +
		"HMAC_SIGNATURE_PLACEHOLDER"

	b.ResetTimer()
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		parts := strings.SplitN(devToken, ".", 3)
		if len(parts) != 3 {
			b.Fatal("invalid token format")
		}
		_, err := decodeJWTSegment(parts[0])
		if err != nil {
			b.Fatalf("header decode: %v", err)
		}
		_, err = decodeJWTSegment(parts[1])
		if err != nil {
			b.Fatalf("payload decode: %v", err)
		}
	}
}

// decodeJWTSegment decodes a base64url-encoded JWT segment.
func decodeJWTSegment(seg string) ([]byte, error) {
	l := len(seg) % 4
	if l > 0 {
		seg += strings.Repeat("=", 4-l)
	}
	return base64.URLEncoding.DecodeString(seg)
}

// ============================================================================
// Tenant Schema Derivation Benchmarks
// ============================================================================

// BenchmarkTenantSchemaDerivation benchmarks SchemaName (SHA-256 + hex truncation).
// Called on every DB operation — must be sub-microsecond.
func BenchmarkTenantSchemaDerivation(b *testing.B) {
	tenantID := "00000000-0000-0000-0000-000000000001"
	b.ResetTimer()
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		_ = benchSchemaName(tenantID)
	}
}

// BenchmarkTenantSchemaDerivation_ManyTenants benchmarks schema name derivation
// across 100 distinct tenant IDs to simulate multi-tenant routing overhead.
func BenchmarkTenantSchemaDerivation_ManyTenants(b *testing.B) {
	tenantIDs := make([]string, 100)
	for i := range tenantIDs {
		tenantIDs[i] = fmt.Sprintf("00000000-0000-0000-0000-%012d", i+1)
	}
	b.ResetTimer()
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		_ = benchSchemaName(tenantIDs[i%100])
	}
}

// BenchmarkTenantSchemaDerivation_Parallel benchmarks concurrent schema derivation.
func BenchmarkTenantSchemaDerivation_Parallel(b *testing.B) {
	tenantIDs := []string{
		"00000000-0000-0000-0000-000000000001",
		"00000000-0000-0000-0000-000000000002",
		"00000000-0000-0000-0000-000000000003",
		"00000000-0000-0000-0000-000000000004",
	}
	b.ResetTimer()
	b.ReportAllocs()
	b.RunParallel(func(pb *testing.PB) {
		i := 0
		for pb.Next() {
			_ = benchSchemaName(tenantIDs[i%len(tenantIDs)])
			i++
		}
	})
}

// benchSchemaName derives the PostgreSQL schema name from a tenant ID.
// Mirrors tenant.SchemaName — local copy to avoid import cycle.
func benchSchemaName(tenantID string) string {
	if tenantID == "" {
		return "_mgmt"
	}
	h := sha256.Sum256([]byte(tenantID))
	return fmt.Sprintf("t_%s", hex.EncodeToString(h[:4]))
}

// ============================================================================
// L1 Cache Benchmarks (freecache)
// ============================================================================

// BenchmarkL1CacheGetHit benchmarks the cache hit path (key present).
func BenchmarkL1CacheGetHit(b *testing.B) {
	c := cache.NewCache(10 * 1024 * 1024) // 10MB

	tenantID := "tenant-001"
	table    := "incidents"
	id       := "inc-001"
	value    := []byte(`{"id":"inc-001","title":"Test","status":"open"}`)

	if err := c.Set(tenantID, table, id, value, 60*time.Second); err != nil {
		b.Fatalf("cache set: %v", err)
	}

	b.ResetTimer()
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		v, ok := c.Get(tenantID, table, id)
		if !ok || len(v) == 0 {
			b.Fatal("expected cache hit")
		}
	}
}

// BenchmarkL1CacheMiss benchmarks the cache miss path (key absent).
func BenchmarkL1CacheMiss(b *testing.B) {
	c := cache.NewCache(10 * 1024 * 1024) // 10MB — intentionally small to ensure misses

	b.ResetTimer()
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		_, _ = c.Get("tenant-001", "incidents", fmt.Sprintf("miss-%010d", i))
	}
}

// BenchmarkL1CacheSet benchmarks the cache write path.
func BenchmarkL1CacheSet(b *testing.B) {
	c := cache.NewCache(100 * 1024 * 1024) // 100MB
	value := []byte(`{"id":"inc-001","title":"Test incident","status":"open","priority":"high"}`)

	b.ResetTimer()
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		id := fmt.Sprintf("inc-%08d", i%10000) // cycle through 10k keys
		if err := c.Set("tenant-001", "incidents", id, value, 60*time.Second); err != nil {
			b.Fatalf("cache set: %v", err)
		}
	}
}

// BenchmarkL1CacheBuildKey benchmarks cache key construction.
func BenchmarkL1CacheBuildKey(b *testing.B) {
	b.ResetTimer()
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		_ = cache.BuildKey("tenant-001", "incidents", "inc-001")
	}
}

// BenchmarkL1Cache_Parallel benchmarks concurrent cache reads across goroutines.
func BenchmarkL1Cache_Parallel(b *testing.B) {
	c := cache.NewCache(50 * 1024 * 1024) // 50MB

	// Pre-populate
	for i := 0; i < 1000; i++ {
		id := fmt.Sprintf("inc-%04d", i)
		_ = c.Set("tenant-001", "incidents", id, []byte(`{"id":"test","status":"open"}`), 60*time.Second)
	}

	b.ResetTimer()
	b.ReportAllocs()
	b.RunParallel(func(pb *testing.PB) {
		i := 0
		for pb.Next() {
			id := fmt.Sprintf("inc-%04d", i%1000)
			c.Get("tenant-001", "incidents", id)
			i++
		}
	})
}

// ============================================================================
// Middleware Hot-Path Benchmarks
// ============================================================================

// BenchmarkMiddlewareChain_PerRequestWork benchmarks the per-request overhead
// of tenant extraction + cache key derivation (the minimal mandatory work per NATS message).
func BenchmarkMiddlewareChain_PerRequestWork(b *testing.B) {
	tenantID := "00000000-0000-0000-0000-000000000001"
	table    := "incidents"
	entityID := "7f3a9b2c-1234-5678-abcd-ef0123456789"

	b.ResetTimer()
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		schema := benchSchemaName(tenantID)
		key    := cache.BuildKey(tenantID, table, entityID)
		_ = schema
		_ = key
	}
}

// ============================================================================
// Freecache Raw Benchmark (comparison baseline — no wrapper)
// ============================================================================

// BenchmarkFreecacheRaw benchmarks freecache.Get directly for comparison with cache.Get.
func BenchmarkFreecacheRaw(b *testing.B) {
	fc := freecache.NewCache(10 * 1024 * 1024)
	key := []byte("tenant-001:incidents:inc-001")
	val := []byte(`{"id":"inc-001","status":"open"}`)
	_ = fc.Set(key, val, 60)

	b.ResetTimer()
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		_, _ = fc.Get(key)
	}
}
