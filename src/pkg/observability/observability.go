// Package observability provides OpenTelemetry initialization for all services.
// Uses resource.New() instead of resource.Merge(resource.Default(), ...) to avoid
// schema URL conflicts (LP-2).
// [traces-to: ALL]
package observability

import (
	"context"
	"fmt"
	"log/slog"
	"os"

	"go.opentelemetry.io/otel/metric"
	sdkmetric "go.opentelemetry.io/otel/sdk/metric"
	"go.opentelemetry.io/otel/sdk/resource"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	semconv "go.opentelemetry.io/otel/semconv/v1.26.0"
	"go.opentelemetry.io/otel/trace"
)

// Provider holds the initialized OTel providers and structured logger.
type Provider struct {
	Tracer   trace.Tracer
	Meter    metric.Meter
	Logger   *slog.Logger
	shutdown []func(context.Context) error
}

// Option is a functional option for Init.
type Option func(*initConfig)

type initConfig struct {
	serviceName    string
	serviceVersion string
	environment    string
	otlpEndpoint   string
	logLevel       slog.Level
	devMode        bool
}

// WithServiceName sets the service name for OTel resource.
func WithServiceName(name string) Option {
	return func(c *initConfig) { c.serviceName = name }
}

// WithServiceVersion sets the service version for OTel resource.
func WithServiceVersion(version string) Option {
	return func(c *initConfig) { c.serviceVersion = version }
}

// WithEnvironment sets the deployment environment for OTel resource.
func WithEnvironment(env string) Option {
	return func(c *initConfig) { c.environment = env }
}

// WithOTLPEndpoint sets the OTLP exporter endpoint.
func WithOTLPEndpoint(endpoint string) Option {
	return func(c *initConfig) { c.otlpEndpoint = endpoint }
}

// WithLogLevel sets the minimum log level.
func WithLogLevel(level slog.Level) Option {
	return func(c *initConfig) { c.logLevel = level }
}

// WithDevMode enables dev-mode logging (text handler, debug level).
func WithDevMode(dev bool) Option {
	return func(c *initConfig) { c.devMode = dev }
}

// Init initializes OpenTelemetry providers and structured logging.
// In dev mode or when OTel exporters are unavailable, it uses no-op providers.
func Init(ctx context.Context, opts ...Option) (*Provider, error) {
	cfg := &initConfig{
		serviceName:    "unknown",
		serviceVersion: "0.0.0",
		environment:    "dev",
		logLevel:       slog.LevelInfo,
	}
	for _, o := range opts {
		o(cfg)
	}

	if cfg.environment == "dev" {
		cfg.devMode = true
	}

	// Build OTel resource — use resource.New() NOT resource.Merge() (LP-2)
	res, err := resource.New(ctx,
		resource.WithAttributes(
			semconv.ServiceNameKey.String(cfg.serviceName),
			semconv.ServiceVersionKey.String(cfg.serviceVersion),
		),
	)
	if err != nil {
		return nil, fmt.Errorf("observability resource: %w", err)
	}

	provider := &Provider{}

	// Initialize trace and metric providers
	tp, mp, shutdownFns, initErr := initProviders(ctx, cfg, res)
	if initErr != nil {
		// In dev mode, fall back to no-op providers
		if cfg.devMode {
			tp = sdktrace.NewTracerProvider(sdktrace.WithResource(res))
			mp = sdkmetric.NewMeterProvider(sdkmetric.WithResource(res))
			shutdownFns = []func(context.Context) error{tp.Shutdown, mp.Shutdown}
		} else {
			return nil, fmt.Errorf("observability init: %w", initErr)
		}
	}

	provider.Tracer = tp.Tracer(cfg.serviceName)
	provider.Meter = mp.Meter(cfg.serviceName)
	provider.shutdown = shutdownFns

	// Initialize structured logger
	provider.Logger = newLogger(cfg)

	return provider, nil
}

// Shutdown flushes and stops all OTel providers. Returns the first error encountered.
func (p *Provider) Shutdown(ctx context.Context) error {
	var firstErr error
	for _, fn := range p.shutdown {
		if err := fn(ctx); err != nil && firstErr == nil {
			firstErr = err
		}
	}
	return firstErr
}

func newLogger(cfg *initConfig) *slog.Logger {
	var handler slog.Handler
	opts := &slog.HandlerOptions{Level: cfg.logLevel}

	if cfg.devMode {
		handler = slog.NewTextHandler(os.Stdout, opts)
	} else {
		handler = slog.NewJSONHandler(os.Stdout, opts)
	}

	return slog.New(handler).With(
		slog.String("service", cfg.serviceName),
		slog.String("version", cfg.serviceVersion),
	)
}
