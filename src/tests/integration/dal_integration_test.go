//go:build integration

// Package integration contains cross-service integration tests.
// [traces-to: US-INC-01.1.01, US-INC-02.1.01, US-INC-04.1.01, US-INC-05.1.01]
package integration

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	dalclient "github.com/motadata/platform/pkg/dal"
	"github.com/motadata/platform/pkg/tenant"
	"github.com/motadata/platform/tests/testutil"
)

// TestDALQueryStruct_SelectBuild verifies QueryStruct select construction.
func TestDALQueryStruct_SelectBuild_MarshalsCorrectly(t *testing.T) {
	qs := dalclient.QueryStruct{
		Operation: "select",
		Table:     "incidents",
		Columns:   []interface{}{"id", "title", "status"},
		Where: &dalclient.WhereClause{
			And: []dalclient.Condition{
				{Field: "status", Op: "eq", Value: "open"},
				{Field: "deleted_at", Op: "is_null"},
			},
		},
		OrderBy: []dalclient.OrderSpec{{Field: "created_at", Desc: true}},
		Limit:   20,
		Offset:  0,
	}

	data, err := json.Marshal(qs)
	require.NoError(t, err)

	var parsed map[string]interface{}
	require.NoError(t, json.Unmarshal(data, &parsed))

	assert.Equal(t, "select", parsed["operation"])
	assert.Equal(t, "incidents", parsed["table"])
	assert.Equal(t, float64(20), parsed["limit"])
}

// TestDALQueryStruct_InsertBuild verifies QueryStruct insert construction.
func TestDALQueryStruct_InsertBuild_MarshalsCorrectly(t *testing.T) {
	qs := dalclient.QueryStruct{
		Operation: "insert",
		Table:     "incidents",
		Values: map[string]interface{}{
			"id":       "inc-001",
			"title":    "Test",
			"status":   "open",
			"priority": "medium",
		},
	}

	data, err := json.Marshal(qs)
	require.NoError(t, err)
	assert.Contains(t, string(data), "inc-001")
}

// TestDALResult_ColumnarFormat verifies DAL result columnar shape.
func TestDALResult_ColumnarFormat_HasCorrectStructure(t *testing.T) {
	result := testutil.SingleRowResult(
		[]string{"id", "title", "status"},
		[]string{"inc-001", "Test", "open"},
	)

	assert.Equal(t, int64(1), result.Total)
	assert.Len(t, result.Columns, 3)
	assert.Len(t, result.Data, 3)
	assert.Equal(t, "inc-001", result.Data[0][0])
	assert.Equal(t, "Test", result.Data[1][0])
	assert.Equal(t, "open", result.Data[2][0])
}

// TestTenantIsolation_ContextCarriesTenantID verifies tenant context propagation.
func TestTenantIsolation_ContextCarriesTenantID(t *testing.T) {
	ctx := testutil.ContextWithTenant(testutil.TestTenantID)
	tenantID, err := tenant.FromContext(ctx)
	require.NoError(t, err)
	assert.Equal(t, testutil.TestTenantID, tenantID)
}

// TestTenantIsolation_MissingTenant_ReturnsError verifies missing tenant detection.
func TestTenantIsolation_MissingTenant_ReturnsError(t *testing.T) {
	_, err := tenant.FromContext(context.Background())
	require.Error(t, err)
}

// TestTenantIsolation_SchemaDerivation verifies schema name construction.
func TestTenantIsolation_SchemaDerivation_IsCorrect(t *testing.T) {
	tests := []struct {
		tenantID string
		want     string
	}{
		{"a1b2c3d4-e5f6-7890-abcd-ef1234567890", "t_a1b2c3d4"},
		{"t_00000001", "t_t_000000"},
		{"abcdefgh", "t_abcdefgh"},
	}
	for _, tt := range tests {
		t.Run(tt.tenantID, func(t *testing.T) {
			schema := tenant.SchemaFromTenantID(tt.tenantID)
			assert.Equal(t, tt.want, schema)
		})
	}
}

// TestMockDALClient_RecordsCalls verifies the mock DAL client.
func TestMockDALClient_RecordsCalls(t *testing.T) {
	mock := testutil.NewMockDALClient()
	ctx := testutil.ContextWithTenant(testutil.TestTenantID)

	qs := dalclient.QueryStruct{Operation: "select", Table: "incidents"}
	_, err := mock.Query(ctx, qs)
	require.NoError(t, err)
	assert.Len(t, mock.QueryCalls, 1)

	mqS := dalclient.QueryStruct{Operation: "insert", Table: "incidents"}
	_, err = mock.Mutate(ctx, mqS)
	require.NoError(t, err)
	assert.Len(t, mock.MutateCalls, 1)

	_, err = mock.Batch(ctx, []dalclient.QueryStruct{qs, mqS})
	require.NoError(t, err)
	assert.Len(t, mock.BatchCalls, 1)
}

// TestMockDALClient_ReturnsConfiguredErrors verifies mock error behavior.
func TestMockDALClient_ReturnsConfiguredErrors(t *testing.T) {
	mock := testutil.NewMockDALClient()
	mock.QueryErr = assert.AnError
	ctx := testutil.ContextWithTenant(testutil.TestTenantID)

	_, err := mock.Query(ctx, dalclient.QueryStruct{})
	assert.Error(t, err)
}

// TestMockL1Cache_HitMissPattern verifies cache behavior.
func TestMockL1Cache_HitMissPattern(t *testing.T) {
	cache := testutil.NewMockL1Cache()
	ctx := context.Background()

	// Miss
	data, err := cache.Get(ctx, testutil.TestTenantID, "incidents", "inc-001")
	require.NoError(t, err)
	assert.Nil(t, data)
	assert.Equal(t, 1, cache.Gets)

	// Set
	require.NoError(t, cache.Set(ctx, testutil.TestTenantID, "incidents", "inc-001", []byte("cached")))
	assert.Equal(t, 1, cache.Sets)

	// Hit
	data, err = cache.Get(ctx, testutil.TestTenantID, "incidents", "inc-001")
	require.NoError(t, err)
	assert.Equal(t, []byte("cached"), data)

	// Delete and miss
	require.NoError(t, cache.Del(ctx, testutil.TestTenantID, "incidents", "inc-001"))
	data, _ = cache.Get(ctx, testutil.TestTenantID, "incidents", "inc-001")
	assert.Nil(t, data)
}
