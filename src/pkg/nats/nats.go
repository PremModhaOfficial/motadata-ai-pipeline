// Package nats provides the hybrid NATS client used by all services.
// Core nc.Request() for synchronous RPC, JetStream js.PublishMsg() for domain events.
// STUB — sdk-implementor will provide the full implementation.
// [traces-to: all-services]
package nats

import (
	"context"
	"log/slog"
	"time"

	"github.com/nats-io/nats.go"
	"github.com/nats-io/nats.go/jetstream"
	"go.opentelemetry.io/otel/metric"
	"go.opentelemetry.io/otel/trace"
)

// Option configures the Client.
type Option func(*clientConfig)

type clientConfig struct {
	url    string
	name   string
	logger *slog.Logger
	tracer trace.Tracer
	meter  metric.Meter
}

// WithURL sets the NATS server URL.
func WithURL(url string) Option {
	return func(c *clientConfig) { c.url = url }
}

// WithName sets the client name for connection identification.
func WithName(name string) Option {
	return func(c *clientConfig) { c.name = name }
}

// WithLogger sets the structured logger.
func WithLogger(logger *slog.Logger) Option {
	return func(c *clientConfig) { c.logger = logger }
}

// WithTracer sets the OpenTelemetry tracer.
func WithTracer(tracer trace.Tracer) Option {
	return func(c *clientConfig) { c.tracer = tracer }
}

// WithMeter sets the OpenTelemetry meter.
func WithMeter(meter metric.Meter) Option {
	return func(c *clientConfig) { c.meter = meter }
}

// Client wraps nats.Conn and JetStream for hybrid communication.
type Client struct {
	nc     *nats.Conn
	js     jetstream.JetStream
	logger *slog.Logger
}

// NewClient connects to NATS and initializes JetStream context.
func NewClient(ctx context.Context, opts ...Option) (*Client, error) {
	cfg := &clientConfig{url: nats.DefaultURL}
	for _, o := range opts {
		o(cfg)
	}

	nc, err := nats.Connect(cfg.url, nats.Name(cfg.name))
	if err != nil {
		return nil, err
	}

	js, err := jetstream.New(nc)
	if err != nil {
		nc.Close()
		return nil, err
	}

	return &Client{nc: nc, js: js, logger: cfg.logger}, nil
}

// Request sends a synchronous request via core NATS nc.Request().
func (c *Client) Request(_ context.Context, subject string, data []byte, timeout time.Duration) (*nats.Msg, error) {
	return c.nc.Request(subject, data, timeout)
}

// EnsureStream creates or updates a JetStream stream (idempotent).
func (c *Client) EnsureStream(cfg jetstream.StreamConfig) error {
	ctx := context.Background()
	_, err := c.js.CreateOrUpdateStream(ctx, cfg)
	return err
}

// Close drains and closes the NATS connection.
func (c *Client) Close(_ context.Context) error {
	return c.nc.Drain()
}

// DefaultStreamConfig returns a WorkQueue stream config for a service.
func DefaultStreamConfig(serviceName string) jetstream.StreamConfig {
	return jetstream.StreamConfig{
		Name:      serviceName,
		Retention: jetstream.WorkQueuePolicy,
		MaxAge:    7 * 24 * time.Hour,
		Replicas:  1,
	}
}
