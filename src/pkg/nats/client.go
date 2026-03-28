// Package nats provides a high-level NATS client with JetStream support.
// [traces-to: SDK]
package nats

import (
	"context"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/nats-io/nats.go"
	"go.opentelemetry.io/otel/metric"
	"go.opentelemetry.io/otel/trace"

	tenantPkg "github.com/motadata/platform/pkg/tenant"
)

// Client wraps a NATS connection with JetStream, tracing, and metrics.
type Client struct {
	nc     *nats.Conn
	js     nats.JetStreamContext
	logger *slog.Logger
	tracer trace.Tracer
	meter  metric.Meter
}

// ClientOption configures the Client.
type ClientOption func(*clientConfig)

type clientConfig struct {
	url    string
	name   string
	logger *slog.Logger
	tracer trace.Tracer
	meter  metric.Meter
}

// WithURL sets the NATS server URL.
func WithURL(url string) ClientOption {
	return func(c *clientConfig) { c.url = url }
}

// WithName sets the client connection name.
func WithName(name string) ClientOption {
	return func(c *clientConfig) { c.name = name }
}

// WithLogger sets the structured logger.
func WithLogger(logger *slog.Logger) ClientOption {
	return func(c *clientConfig) { c.logger = logger }
}

// WithTracer sets the OTel tracer.
func WithTracer(tracer trace.Tracer) ClientOption {
	return func(c *clientConfig) { c.tracer = tracer }
}

// WithMeter sets the OTel meter.
func WithMeter(meter metric.Meter) ClientOption {
	return func(c *clientConfig) { c.meter = meter }
}

// NewClient creates a new NATS client with JetStream support.
func NewClient(_ context.Context, opts ...ClientOption) (*Client, error) {
	cfg := &clientConfig{
		url:    "nats://localhost:4222",
		name:   "motadata-service",
		logger: slog.Default(),
	}
	for _, opt := range opts {
		opt(cfg)
	}

	natsOpts := []nats.Option{
		nats.Name(cfg.name),
		nats.MaxReconnects(-1),
		nats.ReconnectWait(2 * time.Second),
		nats.PingInterval(20 * time.Second),
		nats.MaxPingsOutstanding(5),
	}

	nc, err := nats.Connect(cfg.url, natsOpts...)
	if err != nil {
		return nil, fmt.Errorf("nats connect to %s: %w", cfg.url, err)
	}

	js, err := nc.JetStream()
	if err != nil {
		nc.Close()
		return nil, fmt.Errorf("nats jetstream init: %w", err)
	}

	return &Client{
		nc:     nc,
		js:     js,
		logger: cfg.logger,
		tracer: cfg.tracer,
		meter:  cfg.meter,
	}, nil
}

// Close drains and closes the NATS connection.
func (c *Client) Close(_ context.Context) error {
	if c.nc != nil {
		return c.nc.Drain()
	}
	return nil
}

// Conn returns the underlying NATS connection.
func (c *Client) Conn() *nats.Conn {
	return c.nc
}

// JetStream returns the JetStream context.
func (c *Client) JetStream() nats.JetStreamContext {
	return c.js
}

// EnsureStream creates or updates a JetStream stream (idempotent).
func (c *Client) EnsureStream(cfg *nats.StreamConfig) error {
	return EnsureStream(c.js, cfg)
}

// RequestMsg sends a request-reply message via core NATS.
func (c *Client) RequestMsg(msg *nats.Msg, timeout time.Duration) (*nats.Msg, error) {
	return c.nc.RequestMsg(msg, timeout)
}

// Request sends a request-reply via core NATS with tenant context propagation.
// The context is used to extract tenant/user/request IDs and set them as NATS headers.
func (c *Client) Request(ctx context.Context, subject string, data []byte, timeout time.Duration) (*nats.Msg, error) {
	msg := &nats.Msg{
		Subject: subject,
		Data:    data,
		Header:  nats.Header{},
	}

	// Propagate tenant context as NATS headers.
	if tc := tenantPkg.TenantFromContext(ctx); tc != nil {
		msg.Header.Set(HeaderTenantID, tc.TenantID)
		msg.Header.Set(HeaderUserID, tc.ActorID)
		msg.Header.Set(HeaderRequestID, tc.RequestID)
	}

	return c.nc.RequestMsg(msg, timeout)
}

// QueueSubscribe registers a queue subscriber on core NATS.
func (c *Client) QueueSubscribe(subject, queue string, handler nats.MsgHandler) (*nats.Subscription, error) {
	return c.nc.QueueSubscribe(subject, queue, handler)
}

// JetStreamQueueSubscribe registers a durable queue subscriber on JetStream.
func (c *Client) JetStreamQueueSubscribe(subject, queue string, handler nats.MsgHandler, opts ...nats.SubOpt) (*nats.Subscription, error) {
	return c.js.QueueSubscribe(subject, queue, handler, opts...)
}

// Publish publishes an event via JetStream (NOT core NATS nc.Publish which is forbidden).
func (c *Client) Publish(subject string, data []byte, headers nats.Header) error {
	msg := &nats.Msg{
		Subject: subject,
		Data:    data,
		Header:  headers,
	}
	_, err := c.js.PublishMsg(msg)
	return err
}

// DefaultStreamConfig creates a standard stream config for a service.
// Stream name is derived from service name (uppercased, hyphens to underscores).
// Subjects: ["tenant.*.{service}.*.event.>"]
func DefaultStreamConfig(serviceName string) *nats.StreamConfig {
	streamName := strings.ToUpper(strings.ReplaceAll(serviceName, "-", "_"))
	return &nats.StreamConfig{
		Name:      streamName,
		Subjects:  []string{fmt.Sprintf("tenant.*.%s.*.event.>", serviceName)},
		Retention: nats.WorkQueuePolicy,
		Storage:   nats.FileStorage,
		Replicas:  1,
		MaxAge:    7 * 24 * time.Hour,
	}
}
