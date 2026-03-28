// Package dal provides a NATS-based client for the Data Access Layer service.
// Entity services use this client instead of pgxpool for all database operations.
// [traces-to: SDK]
package dal

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/nats-io/nats.go"
	"github.com/vmihailenco/msgpack/v5"

	apperrors "github.com/motadata/platform/pkg/errors"
	"github.com/motadata/platform/pkg/tenant"
)

// DAL NATS subjects.
const (
	SubjectQuery  = "dal.request.query"
	SubjectMutate = "dal.request.mutate"
	SubjectBatch  = "dal.request.batch"
)

// Client wraps NATS request-reply for DAL operations.
// Entity services use this instead of pgxpool.
type Client struct {
	nc      *nats.Conn
	timeout time.Duration
}

// Option configures the Client.
type Option func(*Client)

// WithTimeout sets the request timeout.
func WithTimeout(d time.Duration) Option {
	return func(c *Client) {
		c.timeout = d
	}
}

// NewClient creates a new DAL client.
func NewClient(nc *nats.Conn, opts ...Option) *Client {
	c := &Client{
		nc:      nc,
		timeout: 30 * time.Second,
	}
	for _, opt := range opts {
		opt(c)
	}
	return c
}

// QueryStruct is the JSON DSL for database operations.
type QueryStruct struct {
	Operation string                 `json:"operation"` // select, insert, update, delete
	Table     string                 `json:"table"`
	Schema    string                 `json:"schema,omitempty"` // tenant schema, set automatically
	Columns   []interface{}          `json:"columns,omitempty"`
	Where     *WhereClause           `json:"where,omitempty"`
	OrderBy   []OrderSpec            `json:"order_by,omitempty"`
	GroupBy   []string               `json:"group_by,omitempty"`
	Limit     int                    `json:"limit,omitempty"`
	Offset    int                    `json:"offset,omitempty"`
	Values    map[string]interface{} `json:"values,omitempty"`
	Analytics bool                   `json:"analytics,omitempty"`
}

// WhereClause represents AND/OR filter conditions.
type WhereClause struct {
	And []Condition `json:"and,omitempty"`
	Or  []Condition `json:"or,omitempty"`
}

// Condition represents a single filter condition.
type Condition struct {
	Field      string      `json:"field,omitempty"`
	Op         string      `json:"op"`
	Value      interface{} `json:"value,omitempty"`
	JsonbField string      `json:"jsonb_field,omitempty"`
	Path       string      `json:"path,omitempty"`
}

// OrderSpec specifies sort order.
type OrderSpec struct {
	Field string `json:"field"`
	Desc  bool   `json:"desc,omitempty"`
}

// Result holds MsgPack columnar data from DAL.
type Result struct {
	Columns []string        `msgpack:"columns"`
	Data    [][]interface{} `msgpack:"data"`
	Total   int64           `msgpack:"total"`
}

// MutateResult holds mutation outcome.
type MutateResult struct {
	RowsAffected int64  `msgpack:"rows_affected"`
	ID           string `msgpack:"id"`
}

// BatchResult holds batch operation outcome.
type BatchResult struct {
	Results []MutateResult `msgpack:"results"`
}

// dalRequest is the internal NATS message envelope.
type dalRequest struct {
	TenantID string       `json:"tenant_id"`
	Schema   string       `json:"schema"`
	Query    *QueryStruct `json:"query,omitempty"`
	Queries  []QueryStruct `json:"queries,omitempty"`
}

// Query sends a SELECT QueryStruct to DAL, returns MsgPack columnar result.
func (c *Client) Query(ctx context.Context, qs QueryStruct) (*Result, error) {
	tenantID, err := tenant.FromContext(ctx)
	if err != nil {
		return nil, fmt.Errorf("dal query: %w", err)
	}

	qs.Schema = tenant.SchemaFromTenantID(tenantID)
	qs.Operation = "select"

	data, err := c.send(ctx, SubjectQuery, &dalRequest{
		TenantID: tenantID,
		Schema:   qs.Schema,
		Query:    &qs,
	})
	if err != nil {
		return nil, fmt.Errorf("dal query: %w", err)
	}

	var result Result
	if err := msgpack.Unmarshal(data, &result); err != nil {
		return nil, apperrors.WrapInternal(err, "dal query: unmarshal result")
	}
	return &result, nil
}

// Mutate sends INSERT/UPDATE/DELETE QueryStruct to DAL.
func (c *Client) Mutate(ctx context.Context, qs QueryStruct) (*MutateResult, error) {
	tenantID, err := tenant.FromContext(ctx)
	if err != nil {
		return nil, fmt.Errorf("dal mutate: %w", err)
	}

	qs.Schema = tenant.SchemaFromTenantID(tenantID)

	data, err := c.send(ctx, SubjectMutate, &dalRequest{
		TenantID: tenantID,
		Schema:   qs.Schema,
		Query:    &qs,
	})
	if err != nil {
		return nil, fmt.Errorf("dal mutate: %w", err)
	}

	var result MutateResult
	if err := msgpack.Unmarshal(data, &result); err != nil {
		return nil, apperrors.WrapInternal(err, "dal mutate: unmarshal result")
	}
	return &result, nil
}

// Batch sends multiple operations in one NATS message, executed in a single transaction.
func (c *Client) Batch(ctx context.Context, ops []QueryStruct) (*BatchResult, error) {
	tenantID, err := tenant.FromContext(ctx)
	if err != nil {
		return nil, fmt.Errorf("dal batch: %w", err)
	}

	schema := tenant.SchemaFromTenantID(tenantID)
	for i := range ops {
		ops[i].Schema = schema
	}

	data, err := c.send(ctx, SubjectBatch, &dalRequest{
		TenantID: tenantID,
		Schema:   schema,
		Queries:  ops,
	})
	if err != nil {
		return nil, fmt.Errorf("dal batch: %w", err)
	}

	var result BatchResult
	if err := msgpack.Unmarshal(data, &result); err != nil {
		return nil, apperrors.WrapInternal(err, "dal batch: unmarshal result")
	}
	return &result, nil
}

// send marshals the request, sends via NATS request-reply, and returns raw response.
func (c *Client) send(ctx context.Context, subject string, req *dalRequest) ([]byte, error) {
	payload, err := json.Marshal(req)
	if err != nil {
		return nil, apperrors.WrapInternal(err, "marshal dal request")
	}

	msg := &nats.Msg{
		Subject: subject,
		Data:    payload,
	}

	resp, err := c.nc.RequestMsg(msg, c.timeout)
	if err != nil {
		return nil, apperrors.WrapInternal(err, "dal nats request")
	}

	// Check for error response (JSON with error code).
	if len(resp.Data) > 0 && resp.Data[0] == '{' {
		var errResp struct {
			Error *apperrors.AppError `json:"error"`
		}
		if json.Unmarshal(resp.Data, &errResp) == nil && errResp.Error != nil {
			return nil, errResp.Error
		}
	}

	return resp.Data, nil
}
