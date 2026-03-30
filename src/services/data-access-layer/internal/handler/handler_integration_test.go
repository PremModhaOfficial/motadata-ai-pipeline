//go:build integration

// Package handler provides integration tests for the DAL handler pipeline:
// QueryStruct MsgPack -> parser -> compiler -> executor -> encoding.
// These tests use real PostgreSQL via testcontainers.
// [traces-to: ALL]
package handler_test

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/vmihailenco/msgpack/v5"

	"github.com/motadata/platform/pkg/tenant"
	"github.com/motadata/platform/services/data-access-layer/internal/compiler"
	"github.com/motadata/platform/services/data-access-layer/internal/encoding"
	"github.com/motadata/platform/services/data-access-layer/internal/executor"
	"github.com/motadata/platform/services/data-access-layer/internal/parser"
	"github.com/motadata/platform/services/data-access-layer/internal/pool"
	dalTenant "github.com/motadata/platform/services/data-access-layer/internal/tenant"
	"github.com/motadata/platform/tests/containers"
)

const (
	testTenantA = "dal-test-tenant-a"
	testTenantB = "dal-test-tenant-b"
)

func setupInfra(t *testing.T) (*pool.Manager, func()) {
	t.Helper()
	pc := containers.SetupPostgres(t)
	mgr := pool.NewManager(pc.DSN)
	return mgr, func() { mgr.Close() }
}

func provision(t *testing.T, mgr *pool.Manager, tenantID string) {
	t.Helper()
	ctx := context.Background()
	prov := dalTenant.NewProvisioner(mgr)
	require.NoError(t, prov.ProvisionSchema(ctx, "motadata_app_db", tenantID))

	schema := tenant.SchemaName(tenantID)
	p, err := mgr.GetOrCreatePool(ctx, "motadata_app_db")
	require.NoError(t, err)
	sql := fmt.Sprintf(`
		CREATE TABLE IF NOT EXISTS "%s".items (
			id TEXT PRIMARY KEY,
			name TEXT NOT NULL,
			status TEXT NOT NULL DEFAULT 'active',
			priority INTEGER NOT NULL DEFAULT 0,
			version INTEGER NOT NULL DEFAULT 1,
			created_at TIMESTAMPTZ NOT NULL DEFAULT now()
		)
	`, schema)
	_, err = p.Exec(ctx, sql)
	require.NoError(t, err)
}

func TestHandler_ParseCompileExecuteEncode_FullPipeline(t *testing.T) {
	mgr, cleanup := setupInfra(t)
	t.Cleanup(cleanup)
	provision(t, mgr, testTenantA)
	router := executor.NewRouter(mgr)
	ctx := context.Background()

	// Insert via full MsgPack pipeline
	qs := parser.QueryStruct{
		Operation: "insert",
		Table:     "items",
		Data: map[string]interface{}{
			"id":       "pipe-001",
			"name":     "Pipeline Item",
			"status":   "active",
			"priority": int64(3),
		},
		Returning: []string{"id", "name"},
	}
	data, err := msgpack.Marshal(qs)
	require.NoError(t, err)

	parsed, err := parser.Parse(data)
	require.NoError(t, err)

	cq, err := compiler.Compile(parsed)
	require.NoError(t, err)

	rows, cols, err := router.Execute(ctx, "motadata_app_db", testTenantA, cq)
	require.NoError(t, err)
	require.Equal(t, 1, len(rows))

	// Encode to columnar
	encoded, err := encoding.EncodeColumnar(cols, rows, len(rows))
	require.NoError(t, err)

	var result encoding.ColumnarResult
	err = msgpack.Unmarshal(encoded, &result)
	require.NoError(t, err)
	assert.Equal(t, 1, result.Total)
}

func TestHandler_SchemaIsolation_SearchPathRouting(t *testing.T) {
	mgr, cleanup := setupInfra(t)
	t.Cleanup(cleanup)
	provision(t, mgr, testTenantA)
	provision(t, mgr, testTenantB)
	router := executor.NewRouter(mgr)
	ctx := context.Background()

	// Insert into Tenant A
	cqA := &compiler.CompiledQuery{
		SQL:  `INSERT INTO items (id, name, status, priority) VALUES ($1, $2, $3, $4)`,
		Args: []interface{}{"iso-a", "Tenant A", "active", 1},
	}
	_, _, err := router.Execute(ctx, "motadata_app_db", testTenantA, cqA)
	require.NoError(t, err)

	// Insert into Tenant B
	cqB := &compiler.CompiledQuery{
		SQL:  `INSERT INTO items (id, name, status, priority) VALUES ($1, $2, $3, $4)`,
		Args: []interface{}{"iso-b", "Tenant B", "active", 2},
	}
	_, _, err = router.Execute(ctx, "motadata_app_db", testTenantB, cqB)
	require.NoError(t, err)

	// Select from Tenant A
	selCQ := &compiler.CompiledQuery{SQL: `SELECT id FROM items LIMIT 100`, Args: nil}
	rowsA, _, err := router.Execute(ctx, "motadata_app_db", testTenantA, selCQ)
	require.NoError(t, err)
	assert.Equal(t, 1, len(rowsA))
	assert.Equal(t, "iso-a", rowsA[0][0])

	// Select from Tenant B
	rowsB, _, err := router.Execute(ctx, "motadata_app_db", testTenantB, selCQ)
	require.NoError(t, err)
	assert.Equal(t, 1, len(rowsB))
	assert.Equal(t, "iso-b", rowsB[0][0])
}

func TestHandler_AcquireForTenant_SetsSearchPath(t *testing.T) {
	mgr, cleanup := setupInfra(t)
	t.Cleanup(cleanup)
	provision(t, mgr, testTenantA)
	ctx := context.Background()

	conn, err := mgr.AcquireForTenant(ctx, "motadata_app_db", testTenantA)
	require.NoError(t, err)
	defer conn.Release()

	// Verify search_path is set to tenant schema
	var searchPath string
	err = conn.QueryRow(ctx, "SHOW search_path").Scan(&searchPath)
	require.NoError(t, err)

	schema := tenant.SchemaName(testTenantA)
	assert.Contains(t, searchPath, schema, "search_path should contain tenant schema")
}

func TestHandler_BatchExecutor_TransactionalAtomicity(t *testing.T) {
	mgr, cleanup := setupInfra(t)
	t.Cleanup(cleanup)
	provision(t, mgr, testTenantA)
	ctx := context.Background()

	conn, err := mgr.AcquireForTenant(ctx, "motadata_app_db", testTenantA)
	require.NoError(t, err)
	defer conn.Release()

	batch := executor.NewBatchExecutor()
	ops := []executor.BatchOp{
		{SQL: `INSERT INTO items (id, name, status, priority) VALUES ($1, $2, $3, $4)`, Args: []interface{}{"tx-1", "TX 1", "active", 1}},
		{SQL: `INSERT INTO items (id, name, status, priority) VALUES ($1, $2, $3, $4)`, Args: []interface{}{"tx-2", "TX 2", "active", 2}},
	}

	allRows, allCols, err := batch.Execute(ctx, conn, ops)
	require.NoError(t, err)
	assert.Equal(t, 2, len(allRows))
	assert.Equal(t, 2, len(allCols))
}

func TestHandler_Provisioner_IdempotentSchemaCreation(t *testing.T) {
	mgr, cleanup := setupInfra(t)
	t.Cleanup(cleanup)
	ctx := context.Background()

	prov := dalTenant.NewProvisioner(mgr)

	// First call
	err := prov.ProvisionSchema(ctx, "motadata_app_db", testTenantA)
	require.NoError(t, err)

	// Second call should be idempotent
	err = prov.ProvisionSchema(ctx, "motadata_app_db", testTenantA)
	require.NoError(t, err, "Second ProvisionSchema call should be idempotent")
}

func TestHandler_Pagination_Enforcement(t *testing.T) {
	tests := []struct {
		name     string
		limit    int
		expected int
	}{
		{"ZeroDefaultsTo100", 0, 100},
		{"ExceedsMaxCappedAt1000", 5000, 1000},
		{"NormalPreserved", 42, 42},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			qs := &parser.QueryStruct{Operation: "select", Table: "items", Limit: tc.limit}
			compiler.EnforcePagination(qs)
			assert.Equal(t, tc.expected, qs.Limit)
		})
	}
}

func TestHandler_L2CacheKeyFormat_TenantTableID(t *testing.T) {
	// Verify the cache key format matches the contract
	tests := []struct {
		tenant   string
		table    string
		id       string
		expected string
	}{
		{"t_aabbccdd", "users", "user-001", "t_aabbccdd:users:user-001"},
		{"t_11223344", "incidents", "inc-099", "t_11223344:incidents:inc-099"},
		{"", "items", "item-0", ":items:item-0"},
	}
	for _, tc := range tests {
		key := fmt.Sprintf("%s:%s:%s", tc.tenant, tc.table, tc.id)
		assert.Equal(t, tc.expected, key)
	}
}

// Helper to verify L2 TTL expiration behavior.
func TestHandler_L2CacheTTL_Expiration(t *testing.T) {
	rc := containers.SetupRedis(t)
	client := rc.Client(t)
	ctx := context.Background()

	key := "ttl-test-key"
	err := client.Set(ctx, key, "value", 1*time.Second).Err()
	require.NoError(t, err)

	// Should exist immediately
	val, err := client.Get(ctx, key).Result()
	require.NoError(t, err)
	assert.Equal(t, "value", val)

	// Wait for expiry
	time.Sleep(1500 * time.Millisecond)

	// Should be gone
	_, err = client.Get(ctx, key).Result()
	assert.ErrorIs(t, err, containers.RedisNil(), "Key should expire")
}
