//go:build testing

// Package testutil — DAL mock handlers for unit and integration tests.
// SetupDALMock registers Core NATS queue subscriptions that respond with
// canned MsgPack responses, allowing entity services to be tested without
// a real DAL or database. All payloads are MsgPack-encoded.
// [traces-to: ALL]
package testutil

import (
	"fmt"
	"testing"

	gonats "github.com/nats-io/nats.go"
	"github.com/vmihailenco/msgpack/v5"

	"github.com/motadata/platform/pkg/dal"
)

// ─────────────────────────────────────────────────────────────────────────────
// DAL Mock Registry
// ─────────────────────────────────────────────────────────────────────────────

// DALMockHandler is a function that handles a DAL request and returns a result.
type DALMockHandler func(qs *dal.QueryStruct) (*dal.Result, error)

// DALMock holds registered mock handlers keyed by table+operation.
type DALMock struct {
	t        *testing.T
	nc       *gonats.Conn
	handlers map[string]DALMockHandler
	subs     []*gonats.Subscription
}

// SetupDALMock creates a DALMock that intercepts DAL requests on embedded NATS.
// It subscribes to the wildcard DAL execute and batch subjects for all tenants.
// Handlers must be registered before SetupDALMock is called.
func SetupDALMock(t *testing.T, nc *gonats.Conn) *DALMock {
	t.Helper()
	m := &DALMock{
		t:        t,
		nc:       nc,
		handlers: make(map[string]DALMockHandler),
	}

	// Subscribe to all tenant DAL execute requests
	executeSub, err := nc.Subscribe("tenant.*.dal.query.request.execute", m.handleExecute)
	if err != nil {
		t.Fatalf("SetupDALMock: subscribe execute: %v", err)
	}
	m.subs = append(m.subs, executeSub)

	// Subscribe to all tenant DAL batch requests
	batchSub, err := nc.Subscribe("tenant.*.dal.query.request.batch", m.handleBatch)
	if err != nil {
		t.Fatalf("SetupDALMock: subscribe batch: %v", err)
	}
	m.subs = append(m.subs, batchSub)

	t.Cleanup(func() {
		for _, sub := range m.subs {
			_ = sub.Unsubscribe()
		}
	})

	return m
}

// RegisterHandler registers a handler for a specific table and operation.
// Key format: "{table}:{operation}" e.g. "users:select", "incidents:insert".
func (m *DALMock) RegisterHandler(table, operation string, handler DALMockHandler) {
	key := fmt.Sprintf("%s:%s", table, operation)
	m.handlers[key] = handler
}

// RegisterTableResponse registers a canned Result for all operations on a table.
func (m *DALMock) RegisterTableResponse(table string, result *dal.Result) {
	for _, op := range []string{"select", "insert", "update", "delete"} {
		key := fmt.Sprintf("%s:%s", table, op)
		capturedResult := result // avoid closure capture bug
		m.handlers[key] = func(_ *dal.QueryStruct) (*dal.Result, error) {
			return capturedResult, nil
		}
	}
}

// handleExecute processes a single DAL execute request.
func (m *DALMock) handleExecute(msg *gonats.Msg) {
	m.t.Helper()
	var qs dal.QueryStruct
	if err := msgpack.Unmarshal(msg.Data, &qs); err != nil {
		_ = respondDALError(msg, "INVALID_REQUEST", "failed to unmarshal QueryStruct: "+err.Error())
		return
	}

	key := fmt.Sprintf("%s:%s", qs.Table, qs.Operation)
	handler, ok := m.handlers[key]
	if !ok {
		// Return empty result for unregistered table/operation
		result := &dal.Result{Columns: []string{}, Rows: [][]interface{}{}, Total: 0}
		_ = respondDALResult(msg, result)
		return
	}

	result, err := handler(&qs)
	if err != nil {
		_ = respondDALError(msg, "HANDLER_ERROR", err.Error())
		return
	}
	_ = respondDALResult(msg, result)
}

// handleBatch processes a batch DAL request (multiple operations).
func (m *DALMock) handleBatch(msg *gonats.Msg) {
	m.t.Helper()
	var ops []dal.QueryStruct
	if err := msgpack.Unmarshal(msg.Data, &ops); err != nil {
		_ = respondDALError(msg, "INVALID_REQUEST", "failed to unmarshal batch: "+err.Error())
		return
	}

	batchResult := &dal.BatchResult{Results: make([]dal.Result, len(ops))}
	for i, qs := range ops {
		key := fmt.Sprintf("%s:%s", qs.Table, qs.Operation)
		handler, ok := m.handlers[key]
		if !ok {
			batchResult.Results[i] = dal.Result{Columns: []string{}, Rows: [][]interface{}{}, Total: 0}
			continue
		}
		result, err := handler(&qs)
		if err != nil {
			_ = respondDALError(msg, "HANDLER_ERROR", err.Error())
			return
		}
		batchResult.Results[i] = *result
	}

	data, err := msgpack.Marshal(batchResult)
	if err != nil {
		_ = respondDALError(msg, "MARSHAL_ERROR", err.Error())
		return
	}
	_ = msg.Respond(data)
}

// respondDALResult encodes a dal.Result as MsgPack and responds.
func respondDALResult(msg *gonats.Msg, result *dal.Result) error {
	data, err := msgpack.Marshal(result)
	if err != nil {
		return err
	}
	return msg.Respond(data)
}

// respondDALError sends a MsgPack-encoded error response.
func respondDALError(msg *gonats.Msg, code, message string) error {
	errPayload, err := msgpack.Marshal(map[string]string{"code": code, "message": message})
	if err != nil {
		return err
	}
	reply := &gonats.Msg{
		Data:   errPayload,
		Header: gonats.Header{"Nats-Status": []string{"error"}},
	}
	return msg.RespondMsg(reply)
}

// ─────────────────────────────────────────────────────────────────────────────
// Canned DAL Result builders
// ─────────────────────────────────────────────────────────────────────────────

// NewDALSingleRowResult creates a dal.Result with a single row.
// columns and values must be the same length.
func NewDALSingleRowResult(columns []string, values []interface{}) *dal.Result {
	return &dal.Result{
		Columns: columns,
		Rows:    [][]interface{}{values},
		Total:   1,
	}
}

// NewDALEmptyResult creates an empty dal.Result (no rows found).
func NewDALEmptyResult(columns ...string) *dal.Result {
	return &dal.Result{
		Columns: columns,
		Rows:    [][]interface{}{},
		Total:   0,
	}
}

// NewDALMultiRowResult creates a dal.Result with multiple rows.
func NewDALMultiRowResult(columns []string, rows [][]interface{}) *dal.Result {
	return &dal.Result{
		Columns: columns,
		Rows:    rows,
		Total:   len(rows),
	}
}

// UserToDALColumns returns the standard column set for users table queries.
func UserToDALColumns() []string {
	return []string{
		"id", "tenant_id", "email", "first_name", "last_name",
		"display_name", "status", "timezone", "locale", "version",
		"created_at", "updated_at",
	}
}

// IncidentToDALColumns returns the standard column set for incidents table queries.
func IncidentToDALColumns() []string {
	return []string{
		"id", "tenant_id", "subject", "description", "status", "priority",
		"urgency", "impact", "category_id", "assignee_id", "assignee_type",
		"requester_id", "source", "version", "created_at", "updated_at", "created_by",
	}
}
