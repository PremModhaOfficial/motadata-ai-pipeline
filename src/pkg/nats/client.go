// Package nats provides the NATS client SDK for the hybrid RPC/event model.
// Core NATS nc.Request() for synchronous RPC, JetStream WorkQueue for durable events.
// nc.Publish() is FORBIDDEN — use Request() for RPC or PublishEvent() for events.
// [traces-to: ALL]
package nats

import (
	"context"
	"fmt"
	"log/slog"
	"strings"
	"time"

	gonats "github.com/nats-io/nats.go"
	"go.opentelemetry.io/otel/metric"
	"go.opentelemetry.io/otel/trace"

	"github.com/motadata/platform/pkg/tenant"
)

// Client wraps a NATS connection with helpers for the hybrid RPC/event model.
type Client struct {
	nc     *gonats.Conn
	js     gonats.JetStreamContext
	logger *slog.Logger
	tracer trace.Tracer
	meter  metric.Meter
	name   string
}

// Option is a functional option for NewClient.
type Option func(*clientConfig)

type clientConfig struct {
	url           string
	name          string
	logger        *slog.Logger
	tracer        trace.Tracer
	meter         metric.Meter
	maxReconnects int
	reconnectWait time.Duration
}

// WithURL sets the NATS server URL.
func WithURL(url string) Option {
	return func(c *clientConfig) { c.url = url }
}

// WithName sets the connection name.
func WithName(name string) Option {
	return func(c *clientConfig) { c.name = name }
}

// WithLogger sets a structured logger on the client.
func WithLogger(logger *slog.Logger) Option {
	return func(c *clientConfig) { c.logger = logger }
}

// WithTracer sets an OTel tracer on the client.
func WithTracer(tracer trace.Tracer) Option {
	return func(c *clientConfig) { c.tracer = tracer }
}

// WithMeter sets an OTel meter on the client.
func WithMeter(meter metric.Meter) Option {
	return func(c *clientConfig) { c.meter = meter }
}

// WithMaxReconnects sets the maximum number of reconnect attempts.
func WithMaxReconnects(n int) Option {
	return func(c *clientConfig) { c.maxReconnects = n }
}

// WithReconnectWait sets the wait time between reconnect attempts.
func WithReconnectWait(d time.Duration) Option {
	return func(c *clientConfig) { c.reconnectWait = d }
}

// NewClient creates and connects a new NATS client.
func NewClient(_ context.Context, opts ...Option) (*Client, error) {
	cfg := &clientConfig{
		url:           gonats.DefaultURL,
		maxReconnects: 60,
		reconnectWait: 2 * time.Second,
		logger:        slog.Default(),
	}
	for _, o := range opts {
		o(cfg)
	}

	natsOpts := []gonats.Option{
		gonats.Name(cfg.name),
		gonats.MaxReconnects(cfg.maxReconnects),
		gonats.ReconnectWait(cfg.reconnectWait),
		gonats.DisconnectErrHandler(func(_ *gonats.Conn, err error) {
			if cfg.logger != nil && err != nil {
				cfg.logger.Warn("nats disconnected", slog.String("error", err.Error()))
			}
		}),
		gonats.ReconnectHandler(func(_ *gonats.Conn) {
			if cfg.logger != nil {
				cfg.logger.Info("nats reconnected")
			}
		}),
	}

	nc, err := gonats.Connect(cfg.url, natsOpts...)
	if err != nil {
		return nil, fmt.Errorf("nats connect: %w", err)
	}

	js, err := nc.JetStream()
	if err != nil {
		nc.Close()
		return nil, fmt.Errorf("nats jetstream: %w", err)
	}

	return &Client{
		nc:     nc,
		js:     js,
		logger: cfg.logger,
		tracer: cfg.tracer,
		meter:  cfg.meter,
		name:   cfg.name,
	}, nil
}

// Request sends a synchronous RPC request via Core NATS nc.Request().
// It injects tenant context from ctx into NATS headers.
// Returns the reply message or error on timeout.
func (c *Client) Request(ctx context.Context, subject string, data []byte, timeout time.Duration) (*gonats.Msg, error) {
	msg := &gonats.Msg{
		Subject: subject,
		Data:    data,
		Header:  gonats.Header{},
	}

	// Inject tenant context from ctx into NATS headers
	if tc, ok := tenant.FromContext(ctx); ok {
		tenant.InjectHeaders(msg, tc)
	}

	reply, err := c.nc.RequestMsg(msg, timeout)
	if err != nil {
		return nil, fmt.Errorf("nats request %s: %w", subject, err)
	}
	return reply, nil
}

// Close gracefully closes the NATS connection.
func (c *Client) Close(_ context.Context) error {
	if c.nc == nil {
		return nil
	}
	return c.nc.Drain()
}

// Drain gracefully drains the NATS connection (alias for Close).
func (c *Client) Drain() error {
	if c.nc != nil {
		return c.nc.Drain()
	}
	return nil
}

// Status returns nil if the NATS connection is healthy.
func (c *Client) Status() error {
	if c.nc == nil || c.nc.Status() != gonats.CONNECTED {
		return gonats.ErrConnectionClosed
	}
	return nil
}

// Conn returns the underlying NATS connection.
func (c *Client) Conn() *gonats.Conn { return c.nc }

// JS returns the JetStream context.
func (c *Client) JS() gonats.JetStreamContext { return c.js }

// DefaultStreamConfig returns a default WorkQueue JetStream stream configuration
// for the given service name. Stream name is upper-cased, subjects follow convention.
func DefaultStreamConfig(serviceName string) *gonats.StreamConfig {
	streamName := strings.ToUpper(strings.ReplaceAll(serviceName, "-", "_"))
	return &gonats.StreamConfig{
		Name:      streamName,
		Subjects:  []string{fmt.Sprintf("tenant.*.%s.*.event.>", serviceName)},
		Retention: gonats.WorkQueuePolicy,
		MaxAge:    7 * 24 * time.Hour,
		Replicas:  1,
	}
}
