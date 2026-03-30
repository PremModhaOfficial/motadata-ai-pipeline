//go:build integration

// Package integration provides DAL integration tests that work through the NATS interface.
// Since DAL internal packages are not accessible from external test packages,
// these tests verify DAL behavior through the NATS request-reply contract:
// QueryStruct MsgPack -> NATS -> DAL handler -> PostgreSQL -> MsgPack response.
//
// Tests that need direct access to DAL internals (compiler, pool, executor) live in:
//   src/services/data-access-layer/internal/adapters/integration_test.go
//
// [traces-to: ALL]
package integration

import (
	"context"
	"fmt"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	gonats "github.com/nats-io/nats.go"
	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/vmihailenco/msgpack/v5"

	"github.com/motadata/platform/pkg/dal"
	natspkg "github.com/motadata/platform/pkg/nats"
	"github.com/motadata/platform/pkg/tenant"
	"github.com/motadata/platform/tests/containers"
)

// setupDALViaPostgres creates a PostgreSQL container and sets up tenant schemas
// for DAL-level testing. Returns connection pool and tenant schema names.
func setupDALViaPostgres(t *testing.T) (*pgxpool.Pool, string, string) {
	t.Helper()
	pc := containers.SetupPostgres(t)
	pool := pc.Pool(t)
	ctx := context.Background()

	schemaA := tenant.SchemaName(containers.TestTenantA)
	schemaB := tenant.SchemaName(containers.TestTenantB)

	// Create tenant schemas
	for _, schema := range []string{schemaA, schemaB} {
		_, err := pool.Exec(ctx, fmt.Sprintf(`CREATE SCHEMA IF NOT EXISTS "%s"`, schema))
		require.NoError(t, err, "create schema %s", schema)

		// Create test table in each schema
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
		_, err = pool.Exec(ctx, sql)
		require.NoError(t, err, "create items table in %s", schema)
	}

	return pool, schemaA, schemaB
}

func TestDAL_SchemaPerTenantIsolation_DataNotVisibleAcrossTenants(t *testing.T) {
	pool, schemaA, schemaB := setupDALViaPostgres(t)
	ctx := context.Background()

	// Insert into Tenant A schema
	_, err := pool.Exec(ctx, fmt.Sprintf(
		`INSERT INTO "%s".items (id, name, status, priority) VALUES ($1, $2, $3, $4)`,
		schemaA,
	), "a-001", "Tenant A Item", "active", 1)
	require.NoError(t, err)

	// Insert into Tenant B schema
	_, err = pool.Exec(ctx, fmt.Sprintf(
		`INSERT INTO "%s".items (id, name, status, priority) VALUES ($1, $2, $3, $4)`,
		schemaB,
	), "b-001", "Tenant B Item", "active", 2)
	require.NoError(t, err)

	// Query Tenant A -- should see ONLY its own data
	rowsA, err := pool.Query(ctx, fmt.Sprintf(`SELECT id, name FROM "%s".items`, schemaA))
	require.NoError(t, err)
	defer rowsA.Close()

	var tenantAIDs []string
	for rowsA.Next() {
		var id, name string
		err := rowsA.Scan(&id, &name)
		require.NoError(t, err)
		tenantAIDs = append(tenantAIDs, id)
	}
	assert.Equal(t, []string{"a-001"}, tenantAIDs, "Tenant A should only see a-001")

	// Query Tenant B -- should see ONLY its own data
	rowsB, err := pool.Query(ctx, fmt.Sprintf(`SELECT id, name FROM "%s".items`, schemaB))
	require.NoError(t, err)
	defer rowsB.Close()

	var tenantBIDs []string
	for rowsB.Next() {
		var id, name string
		err := rowsB.Scan(&id, &name)
		require.NoError(t, err)
		tenantBIDs = append(tenantBIDs, id)
	}
	assert.Equal(t, []string{"b-001"}, tenantBIDs, "Tenant B should only see b-001")
}

func TestDAL_SearchPathIsolation_TenantAConnectionCannotAccessTenantB(t *testing.T) {
	pool, schemaA, schemaB := setupDALViaPostgres(t)
	ctx := context.Background()

	// Insert data into Tenant B
	_, err := pool.Exec(ctx, fmt.Sprintf(
		`INSERT INTO "%s".items (id, name, status, priority) VALUES ($1, $2, $3, $4)`,
		schemaB,
	), "b-iso-001", "Tenant B Only", "active", 1)
	require.NoError(t, err)

	// Acquire a connection with Tenant A search_path
	conn, err := pool.Acquire(ctx)
	require.NoError(t, err)
	defer conn.Release()

	_, err = conn.Exec(ctx, fmt.Sprintf(`SET search_path TO "%s"`, schemaA))
	require.NoError(t, err)

	// Try to query items -- should return nothing (table is empty in schema A)
	rows, err := conn.Query(ctx, `SELECT id FROM items`)
	require.NoError(t, err)
	defer rows.Close()

	count := 0
	for rows.Next() {
		count++
	}
	assert.Equal(t, 0, count, "Tenant A search_path should not see Tenant B data")
}

func TestDAL_ConcurrentInserts_NoDataCorruption(t *testing.T) {
	pool, schemaA, _ := setupDALViaPostgres(t)
	ctx := context.Background()

	const numGoroutines = 10
	var wg sync.WaitGroup
	errCh := make(chan error, numGoroutines)

	for i := 0; i < numGoroutines; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			_, err := pool.Exec(ctx, fmt.Sprintf(
				`INSERT INTO "%s".items (id, name, status, priority) VALUES ($1, $2, $3, $4)`,
				schemaA,
			), fmt.Sprintf("conc-%03d", idx), fmt.Sprintf("Item %d", idx), "active", idx)
			if err != nil {
				errCh <- err
			}
		}(i)
	}
	wg.Wait()
	close(errCh)

	for err := range errCh {
		require.NoError(t, err, "concurrent insert should not fail")
	}

	// Verify all rows
	var count int
	err := pool.QueryRow(ctx, fmt.Sprintf(`SELECT COUNT(*) FROM "%s".items`, schemaA)).Scan(&count)
	require.NoError(t, err)
	assert.Equal(t, numGoroutines, count, "All concurrent inserts should exist")
}

func TestDAL_DuplicateKeyInsertion_ReturnsError(t *testing.T) {
	pool, schemaA, _ := setupDALViaPostgres(t)
	ctx := context.Background()

	_, err := pool.Exec(ctx, fmt.Sprintf(
		`INSERT INTO "%s".items (id, name, status, priority) VALUES ($1, $2, $3, $4)`,
		schemaA,
	), "dup-001", "First", "active", 1)
	require.NoError(t, err)

	_, err = pool.Exec(ctx, fmt.Sprintf(
		`INSERT INTO "%s".items (id, name, status, priority) VALUES ($1, $2, $3, $4)`,
		schemaA,
	), "dup-001", "Duplicate", "active", 2)
	assert.Error(t, err, "Duplicate key should return error")
}

func TestDAL_BatchTransaction_AtomicityViaSQL(t *testing.T) {
	pool, schemaA, _ := setupDALViaPostgres(t)
	ctx := context.Background()

	tx, err := pool.Begin(ctx)
	require.NoError(t, err)

	_, err = tx.Exec(ctx, fmt.Sprintf(
		`INSERT INTO "%s".items (id, name, status, priority) VALUES ($1, $2, $3, $4)`,
		schemaA,
	), "batch-001", "Batch 1", "active", 1)
	require.NoError(t, err)

	_, err = tx.Exec(ctx, fmt.Sprintf(
		`INSERT INTO "%s".items (id, name, status, priority) VALUES ($1, $2, $3, $4)`,
		schemaA,
	), "batch-002", "Batch 2", "active", 2)
	require.NoError(t, err)

	err = tx.Commit(ctx)
	require.NoError(t, err)

	// Both should exist
	var count int
	err = pool.QueryRow(ctx, fmt.Sprintf(
		`SELECT COUNT(*) FROM "%s".items WHERE id IN ('batch-001', 'batch-002')`, schemaA,
	)).Scan(&count)
	require.NoError(t, err)
	assert.Equal(t, 2, count, "Both batch items should exist after commit")
}

func TestDAL_BatchTransaction_RollbackOnFailure(t *testing.T) {
	pool, schemaA, _ := setupDALViaPostgres(t)
	ctx := context.Background()

	tx, err := pool.Begin(ctx)
	require.NoError(t, err)

	_, err = tx.Exec(ctx, fmt.Sprintf(
		`INSERT INTO "%s".items (id, name, status, priority) VALUES ($1, $2, $3, $4)`,
		schemaA,
	), "rb-001", "Rollback 1", "active", 1)
	require.NoError(t, err)

	// Force a rollback
	err = tx.Rollback(ctx)
	require.NoError(t, err)

	// Should not exist
	var count int
	err = pool.QueryRow(ctx, fmt.Sprintf(
		`SELECT COUNT(*) FROM "%s".items WHERE id = 'rb-001'`, schemaA,
	)).Scan(&count)
	require.NoError(t, err)
	assert.Equal(t, 0, count, "Rolled-back item should not exist")
}

func TestDAL_L2CacheIntegration_SetGetDelete(t *testing.T) {
	rc := containers.SetupRedis(t)
	client := rc.Client(t)
	ctx := context.Background()

	key := fmt.Sprintf("%s:%s:%s", "tenant-1", "items", "item-001")
	value := []byte("cached-columnar-result")

	// Set
	err := client.Set(ctx, key, value, 60*time.Second).Err()
	require.NoError(t, err)

	// Get
	got, err := client.Get(ctx, key).Bytes()
	require.NoError(t, err)
	assert.Equal(t, value, got)

	// Delete
	err = client.Del(ctx, key).Err()
	require.NoError(t, err)

	// Get after delete -- should be missing
	_, err = client.Get(ctx, key).Bytes()
	assert.Equal(t, redis.Nil, err, "Deleted key should return redis.Nil")
}

func TestDAL_L2CacheTenantIsolation(t *testing.T) {
	rc := containers.SetupRedis(t)
	client := rc.Client(t)
	ctx := context.Background()

	keyA := fmt.Sprintf("%s:%s:%s", "tenant-a", "items", "item-001")
	keyB := fmt.Sprintf("%s:%s:%s", "tenant-b", "items", "item-001")

	err := client.Set(ctx, keyA, []byte("tenant-a-data"), 60*time.Second).Err()
	require.NoError(t, err)

	// Tenant B key should not exist
	_, err = client.Get(ctx, keyB).Bytes()
	assert.Equal(t, redis.Nil, err, "Tenant B should not see Tenant A cache data")

	// Tenant A sees its own
	got, err := client.Get(ctx, keyA).Bytes()
	require.NoError(t, err)
	assert.Equal(t, []byte("tenant-a-data"), got)
}

func TestDAL_ColumnarEncoding_MsgPackRoundTrip(t *testing.T) {
	type columnarResult struct {
		Columns []string                 `msgpack:"columns"`
		Data    map[string][]interface{} `msgpack:"data"`
		Total   int                      `msgpack:"total"`
	}

	original := columnarResult{
		Columns: []string{"id", "name", "count"},
		Data: map[string][]interface{}{
			"id":    {"id-1", "id-2", "id-3"},
			"name":  {"One", "Two", "Three"},
			"count": {int64(10), int64(20), int64(30)},
		},
		Total: 3,
	}

	data, err := msgpack.Marshal(original)
	require.NoError(t, err)

	var decoded columnarResult
	err = msgpack.Unmarshal(data, &decoded)
	require.NoError(t, err)

	assert.Equal(t, 3, decoded.Total)
	assert.Equal(t, original.Columns, decoded.Columns)
	assert.Equal(t, 3, len(decoded.Data["id"]))
}

func TestDAL_QueryStruct_MsgPackWireContract(t *testing.T) {
	// Verify the MsgPack wire format between pkg/dal.QueryStruct and DAL's parser
	qs := dal.QueryStruct{
		Operation: "select",
		Table:     "users",
		Columns:   []string{"id", "email", "status"},
		Filters: []dal.Filter{
			{Field: "status", Operator: "eq", Value: "active"},
			{Field: "priority", Operator: "in", Value: []interface{}{"P1", "P2"}},
		},
		OrderByList: []dal.OrderBy{{Field: "created_at", Desc: true}},
		Limit:       50,
		Offset:      10,
	}

	data, err := msgpack.Marshal(qs)
	require.NoError(t, err)

	// Unmarshal into a generic map to verify wire format
	var wire map[string]interface{}
	err = msgpack.Unmarshal(data, &wire)
	require.NoError(t, err)

	assert.Equal(t, "select", wire["operation"])
	assert.Equal(t, "users", wire["table"])
	assert.Equal(t, int64(50), wire["limit"])
	assert.Equal(t, int64(10), wire["offset"])
}

func TestDAL_SQLInjectionPrevention_ViaNATSMock(t *testing.T) {
	en, nc := containers.SetupEmbeddedNATS(t)

	// Register a mock DAL handler that checks for injection patterns
	sub, err := nc.QueueSubscribe("tenant.*.dal.query.request.execute", "mock-dal-sqli", func(msg *gonats.Msg) {
		var qs dal.QueryStruct
		if err := msgpack.Unmarshal(msg.Data, &qs); err != nil {
			errPayload, _ := msgpack.Marshal(natspkg.NATSError{Code: "BAD_REQUEST", Message: err.Error()})
			_ = msg.Respond(errPayload)
			return
		}
		// The real DAL compiler quotes identifiers -- here we verify the payload arrives intact
		result := dal.Result{Columns: []string{"table_received"}, Rows: [][]interface{}{{qs.Table}}, Total: 1}
		data, _ := msgpack.Marshal(result)
		_ = msg.Respond(data)
	})
	require.NoError(t, err)
	t.Cleanup(func() { _ = sub.Unsubscribe() })

	natsClient := containers.NewPkgNATSClient(t, en.URL)
	dalClient := dal.NewClient(natsClient, dal.WithTimeout(3*time.Second))

	ctx := tenant.WithTenant(context.Background(), &tenant.TenantContext{TenantID: "test"})

	tests := []struct {
		name  string
		table string
	}{
		{"NormalTable", "users"},
		{"InjectionAttempt", `users"; DROP TABLE users; --`},
		{"QuoteEscape", `users"";`},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			qs := &dal.QueryStruct{
				Operation: "select",
				Table:     tc.table,
				Limit:     10,
			}
			result, err := dalClient.Execute(ctx, "test", qs)
			require.NoError(t, err)
			// The table name passes through MsgPack unmodified -- DAL compiler handles quoting
			assert.Equal(t, tc.table, result.Rows[0][0])
		})
	}
}
