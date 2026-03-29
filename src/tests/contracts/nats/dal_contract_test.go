//go:build contract

// Package nats_contracts — DAL QueryStruct wire-format contract tests.
// Verifies that QueryStruct MsgPack payloads built by pkg/dal client
// can be parsed by DAL's internal/parser package.
// This is the wire-format contract between entity services and DAL.
// [traces-to: ALL]
package nats_contracts_test

import (
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/vmihailenco/msgpack/v5"

	"github.com/motadata/platform/pkg/dal"
	"github.com/motadata/platform/services/data-access-layer/internal/parser"
	"github.com/motadata/platform/tests/contracts/helpers"
)

// ─────────────────────────────────────────────────────────────────────────────
// QueryStruct wire-format contract: pkg/dal → DAL parser
// ─────────────────────────────────────────────────────────────────────────────

func TestDALQueryStruct_SelectOp_ClientToParserRoundTrip(t *testing.T) {
	t.Parallel()

	clientQS := helpers.NewSelectQueryStruct("incidents", []string{"id", "title", "status", "priority"})
	clientQS.Filters = []dal.Filter{
		{Field: "status", Operator: "eq", Value: "open"},
		{Field: "priority", Operator: "in", Value: []string{"critical", "high"}},
	}
	clientQS.OrderByList = []dal.OrderBy{
		{Field: "created_at", Desc: true},
	}
	clientQS.Limit = 20
	clientQS.Offset = 0

	data, err := msgpack.Marshal(clientQS)
	require.NoError(t, err)

	parsed, err := parser.Parse(data)
	require.NoError(t, err)

	assert.Equal(t, "select", parsed.Operation)
	assert.Equal(t, "incidents", parsed.Table)
	assert.Equal(t, []string{"id", "title", "status", "priority"}, parsed.Columns)
	assert.Len(t, parsed.Filters, 2)
	assert.Equal(t, "status", parsed.Filters[0].Field)
	assert.Equal(t, "eq", parsed.Filters[0].Operator)
	assert.Equal(t, "created_at", parsed.OrderBy[0].Field)
	assert.True(t, parsed.OrderBy[0].Desc)
	assert.Equal(t, 20, parsed.Limit)
}

func TestDALQueryStruct_InsertOp_ClientToParserRoundTrip(t *testing.T) {
	t.Parallel()

	incidentID := uuid.New().String()
	clientQS := helpers.NewInsertQueryStruct(
		"incidents",
		map[string]interface{}{
			"id":        incidentID,
			"title":     "Memory leak in app-server-01",
			"status":    "open",
			"priority":  "high",
			"tenant_id": "abc12345",
		},
		[]string{"id", "created_at"},
	)

	data, err := msgpack.Marshal(clientQS)
	require.NoError(t, err)

	parsed, err := parser.Parse(data)
	require.NoError(t, err)

	assert.Equal(t, "insert", parsed.Operation)
	assert.Equal(t, "incidents", parsed.Table)
	assert.NotNil(t, parsed.Data)
	assert.Equal(t, incidentID, parsed.Data["id"])
	assert.Equal(t, []string{"id", "created_at"}, parsed.Returning)
}

func TestDALQueryStruct_UpdateOp_ClientToParserRoundTrip(t *testing.T) {
	t.Parallel()

	id := uuid.New().String()
	clientQS := helpers.NewUpdateQueryStruct(
		"incidents",
		id,
		map[string]interface{}{
			"status":      "resolved",
			"resolved_at": "2026-03-29T10:00:00Z",
		},
		[]string{"id", "status", "resolved_at"},
	)

	data, err := msgpack.Marshal(clientQS)
	require.NoError(t, err)

	parsed, err := parser.Parse(data)
	require.NoError(t, err)

	assert.Equal(t, "update", parsed.Operation)
	assert.Equal(t, "incidents", parsed.Table)
	assert.Equal(t, "resolved", parsed.Data["status"])
	require.Len(t, parsed.Filters, 1)
	assert.Equal(t, "id", parsed.Filters[0].Field)
	assert.Equal(t, "eq", parsed.Filters[0].Operator)
}

func TestDALQueryStruct_DeleteOp_ClientToParserRoundTrip(t *testing.T) {
	t.Parallel()

	id := uuid.New().String()
	clientQS := helpers.NewDeleteQueryStruct("incidents", id)

	data, err := msgpack.Marshal(clientQS)
	require.NoError(t, err)

	parsed, err := parser.Parse(data)
	require.NoError(t, err)

	assert.Equal(t, "delete", parsed.Operation)
	assert.Equal(t, "incidents", parsed.Table)
	require.Len(t, parsed.Filters, 1)
	assert.Equal(t, id, parsed.Filters[0].Value)
}

func TestDALQueryStruct_CountOp_ClientToParserRoundTrip(t *testing.T) {
	t.Parallel()

	clientQS := helpers.NewCountQueryStruct("incidents", []dal.Filter{
		{Field: "status", Operator: "eq", Value: "open"},
	})

	data, err := msgpack.Marshal(clientQS)
	require.NoError(t, err)

	parsed, err := parser.Parse(data)
	require.NoError(t, err)

	assert.Equal(t, "count", parsed.Operation)
	assert.Equal(t, "incidents", parsed.Table)
	require.Len(t, parsed.Filters, 1)
}

func TestDALQueryStruct_AnalyticsOp_ForceDuckDBFlagPreserved(t *testing.T) {
	t.Parallel()

	clientQS := helpers.NewAnalyticsQueryStruct(
		"incidents",
		[]string{"priority"},
		[]dal.Aggregate{
			{Function: "COUNT", Field: "id", Alias: "count"},
			{Function: "MAX", Field: "created_at", Alias: "latest"},
		},
	)

	data, err := msgpack.Marshal(clientQS)
	require.NoError(t, err)

	parsed, err := parser.Parse(data)
	require.NoError(t, err)

	assert.True(t, parsed.ForceDuckDB, "ForceDuckDB flag must be preserved for analytics queries")
	assert.Equal(t, []string{"priority"}, parsed.GroupBy)
	require.Len(t, parsed.Aggregates, 2)
	assert.Equal(t, "COUNT", parsed.Aggregates[0].Function)
	assert.Equal(t, "count", parsed.Aggregates[0].Alias)
}

func TestDALBatch_MultipleOps_ClientToParserRoundTrip(t *testing.T) {
	t.Parallel()

	incidentID := uuid.New().String()
	auditID := uuid.New().String()

	ops := []dal.QueryStruct{
		*helpers.NewInsertQueryStruct("incidents", map[string]interface{}{
			"id":     incidentID,
			"title":  "Batch test incident",
			"status": "open",
		}, []string{"id"}),
		*helpers.NewInsertQueryStruct("audit_entries", map[string]interface{}{
			"id":          auditID,
			"entity_type": "incident",
			"entity_id":   incidentID,
			"action":      "created",
		}, []string{"id"}),
	}

	data, err := msgpack.Marshal(ops)
	require.NoError(t, err)

	parsed, err := parser.ParseBatch(data)
	require.NoError(t, err)

	require.Len(t, parsed, 2)
	assert.Equal(t, "insert", parsed[0].Operation)
	assert.Equal(t, "incidents", parsed[0].Table)
	assert.Equal(t, "insert", parsed[1].Operation)
	assert.Equal(t, "audit_entries", parsed[1].Table)
}

func TestDALFilter_AllOperators_SerializeCorrectly(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name     string
		operator string
		value    interface{}
	}{
		{name: "eq", operator: "eq", value: "open"},
		{name: "neq", operator: "neq", value: "closed"},
		{name: "gt", operator: "gt", value: 100},
		{name: "gte", operator: "gte", value: 100},
		{name: "lt", operator: "lt", value: 200},
		{name: "lte", operator: "lte", value: 200},
		{name: "in", operator: "in", value: []string{"a", "b", "c"}},
		{name: "not_in", operator: "not_in", value: []string{"x", "y"}},
		{name: "like", operator: "like", value: "%network%"},
		{name: "ilike", operator: "ilike", value: "%NETWORK%"},
		{name: "is_null", operator: "is_null", value: nil},
		{name: "is_not_null", operator: "is_not_null", value: nil},
	}

	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			qs := &dal.QueryStruct{
				Operation: "select",
				Table:     "incidents",
				Columns:   []string{"id"},
				Filters: []dal.Filter{
					{Field: "test_col", Operator: tc.operator, Value: tc.value},
				},
			}

			data, err := msgpack.Marshal(qs)
			require.NoError(t, err)

			parsed, err := parser.Parse(data)
			require.NoError(t, err)

			require.Len(t, parsed.Filters, 1)
			assert.Equal(t, tc.operator, parsed.Filters[0].Operator)
		})
	}
}
