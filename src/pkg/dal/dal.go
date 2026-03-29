// Package dal — client for communicating with DAL via NATS request-reply.
// [traces-to: ALL]
package dal

import (
	"context"
	"fmt"
	"time"

	"github.com/vmihailenco/msgpack/v5"

	natspkg "github.com/motadata/platform/pkg/nats"
)

// DefaultTimeout is the default NATS request timeout for DAL queries.
const DefaultTimeout = 30 * time.Second

// Client sends QueryStruct requests to DAL via NATS.
type Client struct {
	natsClient *natspkg.Client
	timeout    time.Duration
}

// ClientOption is a functional option for NewClient.
type ClientOption func(*Client)

// WithTimeout sets the DAL request timeout.
func WithTimeout(d time.Duration) ClientOption {
	return func(c *Client) { c.timeout = d }
}

// NewClient creates a DAL client.
func NewClient(nc *natspkg.Client, opts ...ClientOption) *Client {
	c := &Client{
		natsClient: nc,
		timeout:    DefaultTimeout,
	}
	for _, o := range opts {
		o(c)
	}
	return c
}

// Execute sends a single QueryStruct to DAL and returns the columnar result.
// Subject: tenant.{tid}.dal.query.request.execute
func (c *Client) Execute(ctx context.Context, tenantID string, qs *QueryStruct) (*Result, error) {
	data, err := msgpack.Marshal(qs)
	if err != nil {
		return nil, fmt.Errorf("dal execute marshal: %w", err)
	}

	subject := fmt.Sprintf("tenant.%s.dal.query.request.execute", tenantID)
	reply, err := c.natsClient.Request(ctx, subject, data, c.timeout)
	if err != nil {
		return nil, fmt.Errorf("dal execute request: %w", err)
	}

	var result Result
	if err := msgpack.Unmarshal(reply.Data, &result); err != nil {
		return nil, fmt.Errorf("dal execute unmarshal: %w", err)
	}
	return &result, nil
}

// Batch sends multiple QueryStructs in a single transaction to DAL.
// Subject: tenant.{tid}.dal.query.request.batch
func (c *Client) Batch(ctx context.Context, tenantID string, ops []QueryStruct) (*BatchResult, error) {
	data, err := msgpack.Marshal(ops)
	if err != nil {
		return nil, fmt.Errorf("dal batch marshal: %w", err)
	}

	subject := fmt.Sprintf("tenant.%s.dal.query.request.batch", tenantID)
	reply, err := c.natsClient.Request(ctx, subject, data, c.timeout)
	if err != nil {
		return nil, fmt.Errorf("dal batch request: %w", err)
	}

	var result BatchResult
	if err := msgpack.Unmarshal(reply.Data, &result); err != nil {
		return nil, fmt.Errorf("dal batch unmarshal: %w", err)
	}
	return &result, nil
}
