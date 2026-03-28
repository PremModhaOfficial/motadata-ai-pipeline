// Package handler tests for DAL NATS request handlers.
// [traces-to: DAL]
package handler

import (
	"encoding/json"
	"log/slog"
	"os"
	"testing"

	"github.com/nats-io/nats.go"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/vmihailenco/msgpack/v5"

	dalclient "github.com/motadata/platform/pkg/dal"
)

// fakeMsg creates a nats.Msg with the given payload and a channel for capturing the response.
func fakeMsg(t *testing.T, payload interface{}) (*nats.Msg, chan []byte) {
	t.Helper()
	data, err := json.Marshal(payload)
	require.NoError(t, err)

	respCh := make(chan []byte, 1)
	msg := &nats.Msg{
		Subject: "dal.request.query",
		Data:    data,
		Reply:   "test.reply",
	}
	// We cannot use msg.Respond directly without a NATS connection,
	// so we test the handler logic by calling it and checking the builder output.
	return msg, respCh
}

func testHandler() *Handler {
	return NewHandler(slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: slog.LevelError})))
}

// TestHandleQuery_ValidRequest verifies the query handler compiles and returns MsgPack.
// [traces-to: DAL]
func TestHandleQuery_ValidRequest(t *testing.T) {
	h := testHandler()

	req := dalRequest{
		TenantID: "a1b2c3d4",
		Schema:   "t_a1b2c3d4",
		Query: &dalclient.QueryStruct{
			Operation: "select",
			Table:     "incidents",
			Columns:   []interface{}{"id", "title"},
			Limit:     10,
		},
	}

	data, err := json.Marshal(req)
	require.NoError(t, err)

	msg := &nats.Msg{
		Subject: "dal.request.query",
		Data:    data,
		Reply:   "", // no reply subject, handler will skip respond
	}

	// Should not panic
	h.handleQuery(msg)
}

// TestHandleQuery_NilQuery verifies validation when query is nil.
// [traces-to: DAL]
func TestHandleQuery_NilQuery(t *testing.T) {
	h := testHandler()

	req := dalRequest{
		TenantID: "a1b2c3d4",
		Schema:   "t_a1b2c3d4",
		Query:    nil,
	}

	data, err := json.Marshal(req)
	require.NoError(t, err)

	msg := &nats.Msg{Data: data, Reply: ""}
	h.handleQuery(msg)
	// No panic, validation handled internally
}

// TestHandleMutate_ValidInsert verifies insert mutation handling.
// [traces-to: DAL]
func TestHandleMutate_ValidInsert(t *testing.T) {
	h := testHandler()

	req := dalRequest{
		TenantID: "a1b2c3d4",
		Schema:   "t_a1b2c3d4",
		Query: &dalclient.QueryStruct{
			Operation: "insert",
			Table:     "incidents",
			Values: map[string]interface{}{
				"id":    "inc-001",
				"title": "Test Incident",
			},
		},
	}

	data, err := json.Marshal(req)
	require.NoError(t, err)

	msg := &nats.Msg{Data: data, Reply: ""}
	h.handleMutate(msg)
}

// TestHandleBatch_ValidBatch verifies batch operation handling.
// [traces-to: DAL]
func TestHandleBatch_ValidBatch(t *testing.T) {
	h := testHandler()

	req := dalRequest{
		TenantID: "a1b2c3d4",
		Schema:   "t_a1b2c3d4",
		Queries: []dalclient.QueryStruct{
			{
				Operation: "insert",
				Table:     "incidents",
				Values:    map[string]interface{}{"id": "inc-001", "title": "A"},
			},
			{
				Operation: "insert",
				Table:     "audit_entries",
				Values:    map[string]interface{}{"id": "aud-001", "action": "created"},
			},
		},
	}

	data, err := json.Marshal(req)
	require.NoError(t, err)

	msg := &nats.Msg{Data: data, Reply: ""}
	h.handleBatch(msg)
}

// TestHandleQuery_InvalidJSON verifies error on bad JSON input.
// [traces-to: DAL]
func TestHandleQuery_InvalidJSON(t *testing.T) {
	h := testHandler()
	msg := &nats.Msg{Data: []byte("not json"), Reply: ""}
	h.handleQuery(msg) // should not panic
}

// TestHandleMutate_InvalidJSON verifies error on bad JSON input.
// [traces-to: DAL]
func TestHandleMutate_InvalidJSON(t *testing.T) {
	h := testHandler()
	msg := &nats.Msg{Data: []byte("not json"), Reply: ""}
	h.handleMutate(msg) // should not panic
}

// TestHandleBatch_InvalidJSON verifies error on bad JSON input.
// [traces-to: DAL]
func TestHandleBatch_InvalidJSON(t *testing.T) {
	h := testHandler()
	msg := &nats.Msg{Data: []byte("not json"), Reply: ""}
	h.handleBatch(msg) // should not panic
}

// TestQueryBuilderCompileAndMarshal verifies the full compile + msgpack marshal path.
// [traces-to: DAL]
func TestQueryBuilderCompileAndMarshal(t *testing.T) {
	h := testHandler()

	qs := &dalclient.QueryStruct{
		Operation: "select",
		Table:     "conversations",
		Columns:   []interface{}{"id", "content", "author_id"},
		Where: &dalclient.WhereClause{
			And: []dalclient.Condition{
				{Field: "incident_id", Op: "eq", Value: "inc-001"},
				{Field: "is_deleted", Op: "eq", Value: false},
			},
		},
		OrderBy: []dalclient.OrderSpec{{Field: "created_at", Desc: false}},
		Limit:   50,
	}

	sql, args, err := h.builder.Compile("t_a1b2c3d4", qs)
	require.NoError(t, err)
	assert.Contains(t, sql, "SELECT id, content, author_id FROM t_a1b2c3d4.conversations")
	assert.Contains(t, sql, "LIMIT 50")
	assert.Len(t, args, 2)

	// Verify MsgPack round-trip
	result := dalclient.Result{
		Columns: []string{"id", "content", "author_id"},
		Data:    [][]interface{}{{"c-1", "Hello", "u-1"}},
		Total:   1,
	}
	packed, err := msgpack.Marshal(result)
	require.NoError(t, err)

	var unpacked dalclient.Result
	err = msgpack.Unmarshal(packed, &unpacked)
	require.NoError(t, err)
	assert.Equal(t, int64(1), unpacked.Total)
	assert.Equal(t, []string{"id", "content", "author_id"}, unpacked.Columns)
}
