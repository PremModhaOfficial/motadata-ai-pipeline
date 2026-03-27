// Package observability provides OpenTelemetry initialization.
// STUB — sdk-implementor will provide the full implementation.
// [traces-to: all-services]
package observability

import (
	"context"
	"log/slog"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/metric"
	"go.opentelemetry.io/otel/trace"
)

// Option configures OpenTelemetry initialization.
type Option func(*Config)

// Config holds observability configuration.
type Config struct {
	ServiceName    string
	ServiceVersion string
	Environment    string
}

// Provider holds initialized OTel providers.
type Provider struct {
	Logger *slog.Logger
	Tracer trace.Tracer
	Meter  metric.Meter
}

// WithServiceName sets the service name for telemetry.
func WithServiceName(name string) Option {
	return func(c *Config) { c.ServiceName = name }
}

// WithServiceVersion sets the service version for telemetry.
func WithServiceVersion(version string) Option {
	return func(c *Config) { c.ServiceVersion = version }
}

// WithEnvironment sets the deployment environment for telemetry.
func WithEnvironment(env string) Option {
	return func(c *Config) { c.Environment = env }
}

// Init initializes the OpenTelemetry provider.
func Init(_ context.Context, opts ...Option) (*Provider, error) {
	cfg := &Config{}
	for _, o := range opts {
		o(cfg)
	}
	return &Provider{
		Logger: slog.Default(),
		Tracer: trace.NewNoopTracerProvider().Tracer(cfg.ServiceName),
		Meter:  otel.GetMeterProvider().Meter(cfg.ServiceName),
	}, nil
}

// Shutdown flushes and shuts down the telemetry provider.
func (p *Provider) Shutdown(_ context.Context) error {
	return nil
}
