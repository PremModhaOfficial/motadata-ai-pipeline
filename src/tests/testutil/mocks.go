// Package testutil provides mock implementations for cross-cutting testing.
// NOTE: Mocks that depend on service-internal types are defined in per-service test files.
// This file only provides SDK-level mocks (DAL client, L1 cache) and NATS test helpers.
// [traces-to: SDK]
package testutil

import (
	"context"
	"encoding/json"
	"sync"

	dal "github.com/motadata/platform/pkg/dal"
	apperrors "github.com/motadata/platform/pkg/errors"
)

// MockDALClient implements a test-friendly DAL client that records calls
// and returns configurable responses. Entity service tests should use this
// instead of real NATS-based dal.Client.
type MockDALClient struct {
	mu           sync.Mutex
	QueryCalls   []dal.QueryStruct
	MutateCalls  []dal.QueryStruct
	BatchCalls   [][]dal.QueryStruct

	// Configurable responses
	QueryResult  *dal.Result
	QueryErr     error
	MutateResult *dal.MutateResult
	MutateErr    error
	BatchResult  *dal.BatchResult
	BatchErr     error

	// Per-call response queues for sequential testing
	QueryResults  []*dal.Result
	MutateResults []*dal.MutateResult
	queryIdx      int
	mutateIdx     int
}

// NewMockDALClient creates a new mock DAL client with empty defaults.
func NewMockDALClient() *MockDALClient {
	return &MockDALClient{
		QueryResult:  &dal.Result{Columns: []string{}, Data: [][]interface{}{}, Total: 0},
		MutateResult: &dal.MutateResult{RowsAffected: 1, ID: "generated-id"},
		BatchResult:  &dal.BatchResult{Results: []dal.MutateResult{}},
	}
}

// Query records the call and returns the configured result.
func (m *MockDALClient) Query(_ context.Context, qs dal.QueryStruct) (*dal.Result, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.QueryCalls = append(m.QueryCalls, qs)

	if m.queryIdx < len(m.QueryResults) {
		r := m.QueryResults[m.queryIdx]
		m.queryIdx++
		return r, nil
	}
	return m.QueryResult, m.QueryErr
}

// Mutate records the call and returns the configured result.
func (m *MockDALClient) Mutate(_ context.Context, qs dal.QueryStruct) (*dal.MutateResult, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.MutateCalls = append(m.MutateCalls, qs)

	if m.mutateIdx < len(m.MutateResults) {
		r := m.MutateResults[m.mutateIdx]
		m.mutateIdx++
		return r, nil
	}
	return m.MutateResult, m.MutateErr
}

// Batch records the call and returns the configured result.
func (m *MockDALClient) Batch(_ context.Context, ops []dal.QueryStruct) (*dal.BatchResult, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.BatchCalls = append(m.BatchCalls, ops)
	return m.BatchResult, m.BatchErr
}

// Reset clears all recorded calls.
func (m *MockDALClient) Reset() {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.QueryCalls = nil
	m.MutateCalls = nil
	m.BatchCalls = nil
	m.queryIdx = 0
	m.mutateIdx = 0
}

// MockL1Cache implements a simple in-memory L1 cache for testing.
type MockL1Cache struct {
	mu    sync.Mutex
	store map[string][]byte
	Gets  int
	Sets  int
	Dels  int
}

// NewMockL1Cache creates a new mock L1 cache.
func NewMockL1Cache() *MockL1Cache {
	return &MockL1Cache{store: make(map[string][]byte)}
}

// Get retrieves from the mock cache.
func (m *MockL1Cache) Get(_ context.Context, tenantID, table, id string) ([]byte, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.Gets++
	key := tenantID + ":" + table + ":" + id
	data, ok := m.store[key]
	if !ok {
		return nil, nil
	}
	return data, nil
}

// Set stores in the mock cache.
func (m *MockL1Cache) Set(_ context.Context, tenantID, table, id string, data []byte) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.Sets++
	key := tenantID + ":" + table + ":" + id
	m.store[key] = data
	return nil
}

// Del removes from the mock cache.
func (m *MockL1Cache) Del(_ context.Context, tenantID, table, id string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.Dels++
	key := tenantID + ":" + table + ":" + id
	delete(m.store, key)
	return nil
}

// MockEventPublisher records published events for verification.
type MockEventPublisher struct {
	mu     sync.Mutex
	Events []PublishedEvent
	Err    error
}

// PublishedEvent records a single event publication.
type PublishedEvent struct {
	Subject string
	Payload interface{}
}

// NewMockEventPublisher creates a new mock publisher.
func NewMockEventPublisher() *MockEventPublisher {
	return &MockEventPublisher{}
}

// Publish records the event.
func (m *MockEventPublisher) Publish(subject string, payload interface{}) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.Err != nil {
		return m.Err
	}
	m.Events = append(m.Events, PublishedEvent{Subject: subject, Payload: payload})
	return nil
}

// EventCount returns the number of published events.
func (m *MockEventPublisher) EventCount() int {
	m.mu.Lock()
	defer m.mu.Unlock()
	return len(m.Events)
}

// Reset clears all recorded events.
func (m *MockEventPublisher) Reset() {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.Events = nil
}

// --- NATS Test Helpers ---

// NATSRequest builds a JSON NATS request payload matching the gateway proxy format.
func NATSRequest(body interface{}, pathParams, queryParams map[string]string) []byte {
	req := map[string]interface{}{
		"path_params":  pathParams,
		"query_params": queryParams,
	}
	if body != nil {
		bodyBytes, _ := json.Marshal(body)
		req["body"] = json.RawMessage(bodyBytes)
	}
	data, _ := json.Marshal(req)
	return data
}

// EmptyResult returns a DAL Result with zero rows.
func EmptyResult() *dal.Result {
	return &dal.Result{Columns: []string{}, Data: [][]interface{}{}, Total: 0}
}

// SingleRowResult returns a DAL Result with one row of string values.
func SingleRowResult(columns []string, values []string) *dal.Result {
	data := make([][]interface{}, len(columns))
	for i := range columns {
		if i < len(values) {
			data[i] = []interface{}{values[i]}
		} else {
			data[i] = []interface{}{""}
		}
	}
	return &dal.Result{
		Columns: columns,
		Data:    data,
		Total:   1,
	}
}

// NotFoundErr returns a standard not-found error for testing.
func NotFoundErr(entity, id string) error {
	return apperrors.NewNotFound(entity, id)
}
