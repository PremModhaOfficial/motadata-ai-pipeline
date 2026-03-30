//go:build contract

// Package nats_contracts — DAL RPC and columnar response contract tests.
// Verifies DAL RPC round-trips via embedded NATS and columnar MsgPack response format.
// [traces-to: ALL]
package nats_contracts_test

import (
	"testing"
	"time"

	"github.com/google/uuid"
	gonats "github.com/nats-io/nats.go"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/vmihailenco/msgpack/v5"

	"github.com/motadata/platform/pkg/dal"
	"github.com/motadata/platform/services/data-access-layer/internal/parser"
	"github.com/motadata/platform/tests/contracts/helpers"
)

// ─────────────────────────────────────────────────────────────────────────────
// DAL columnar response contract
// ─────────────────────────────────────────────────────────────────────────────

func TestDALColumnarResponse_RoundTrip_ConsumerCanDeserialize(t *testing.T) {
	t.Parallel()

	response := helpers.NewColumnarResponse(
		[]string{"id", "title", "status", "priority", "created_at"},
		[][]interface{}{
			{uuid.New().String(), "Network outage", "open", "critical", "2026-03-29T09:00:00Z"},
			{uuid.New().String(), "Disk full alert", "in_progress", "high", "2026-03-29T08:30:00Z"},
		},
		2,
	)

	data, err := msgpack.Marshal(response)
	require.NoError(t, err)

	var decoded helpers.DALQueryResponse
	helpers.UnmarshalMsgPack(t, data, &decoded)

	require.Len(t, decoded.Columns, 5)
	assert.Equal(t, "id", decoded.Columns[0])
	assert.Equal(t, "title", decoded.Columns[1])
	require.Len(t, decoded.Rows, 2)
	assert.Equal(t, 2, decoded.Total)
	assert.Nil(t, decoded.Error)
}

func TestDALColumnarResponse_ErrorCase_ConsumerCanDeserialize(t *testing.T) {
	t.Parallel()

	errResponse := helpers.NewErrorResponse("NOT_FOUND", "table incidents does not exist")

	data, err := msgpack.Marshal(errResponse)
	require.NoError(t, err)

	var decoded helpers.DALQueryResponse
	helpers.UnmarshalMsgPack(t, data, &decoded)

	require.NotNil(t, decoded.Error)
	assert.Equal(t, "NOT_FOUND", decoded.Error.Code)
	assert.Empty(t, decoded.Columns)
	assert.Empty(t, decoded.Rows)
}

// ─────────────────────────────────────────────────────────────────────────────
// DAL RPC subject contract via embedded NATS
// ─────────────────────────────────────────────────────────────────────────────

func TestDALSubject_ExecuteEndpoint_AcceptsQueryStruct(t *testing.T) {
	t.Parallel()

	url := helpers.StartEmbeddedNATS(t)
	nc := helpers.ConnectNATS(t, url)
	tc := helpers.NewTenantContextFixed("dal-test-tid", "system")

	subject := helpers.BuildSubject(tc.TenantID, "dal", "query", "execute")

	helpers.RegisterRPCHandler(t, nc, subject, "dal-query-execute", func(msg *gonats.Msg) {
		parsed, err := parser.Parse(msg.Data)
		if err != nil {
			helpers.RespondMsgPack(t, msg, helpers.NewErrorResponse("VALIDATION_ERROR", err.Error()))
			return
		}

		switch parsed.Operation {
		case "select":
			helpers.RespondMsgPack(t, msg, helpers.NewColumnarResponse(
				parsed.Columns,
				[][]interface{}{{uuid.New().String(), "Test incident"}},
				1,
			))
		default:
			helpers.RespondMsgPack(t, msg, helpers.NewColumnarResponse(nil, nil, 0))
		}
	})

	qs := helpers.NewSelectQueryStruct("incidents", []string{"id", "title"})
	qs.Filters = []dal.Filter{{Field: "tenant_id", Operator: "eq", Value: tc.TenantID}}
	qs.Limit = 10

	data, err := msgpack.Marshal(qs)
	require.NoError(t, err)

	reply := helpers.RequestReply(t, nc, subject, data, 5*time.Second)

	var resp helpers.DALQueryResponse
	helpers.UnmarshalMsgPack(t, reply.Data, &resp)

	assert.Nil(t, resp.Error)
	assert.Equal(t, []string{"id", "title"}, resp.Columns)
	assert.NotEmpty(t, resp.Rows)
}

func TestDALSubject_BatchEndpoint_AcceptsMultipleOps(t *testing.T) {
	t.Parallel()

	url := helpers.StartEmbeddedNATS(t)
	nc := helpers.ConnectNATS(t, url)
	tc := helpers.NewTenantContextFixed("dal-batch-tid", "system")

	subject := helpers.BuildSubject(tc.TenantID, "dal", "query", "batch")

	helpers.RegisterRPCHandler(t, nc, subject, "dal-query-batch", func(msg *gonats.Msg) {
		ops, err := parser.ParseBatch(msg.Data)
		if err != nil {
			helpers.RespondMsgPack(t, msg, &helpers.DALBatchResponse{
				Error: &helpers.NATSError{Code: "VALIDATION_ERROR", Message: err.Error()},
			})
			return
		}

		results := make([]helpers.DALQueryResponse, len(ops))
		for i, op := range ops {
			results[i] = helpers.DALQueryResponse{
				Columns: op.Returning,
				Rows:    [][]interface{}{{uuid.New().String()}},
				Total:   1,
			}
		}

		helpers.RespondMsgPack(t, msg, &helpers.DALBatchResponse{Results: results})
	})

	ops := []dal.QueryStruct{
		*helpers.NewInsertQueryStruct("incidents", map[string]interface{}{
			"id": uuid.New().String(), "title": "Batch op 1",
		}, []string{"id"}),
		*helpers.NewInsertQueryStruct("audit_entries", map[string]interface{}{
			"id": uuid.New().String(), "action": "created",
		}, []string{"id"}),
	}

	data, err := msgpack.Marshal(ops)
	require.NoError(t, err)

	reply := helpers.RequestReply(t, nc, subject, data, 5*time.Second)

	var resp helpers.DALBatchResponse
	helpers.UnmarshalMsgPack(t, reply.Data, &resp)

	assert.Nil(t, resp.Error)
	require.Len(t, resp.Results, 2)
}
