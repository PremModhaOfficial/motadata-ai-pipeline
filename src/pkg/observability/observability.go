// Package observability provides OpenTelemetry setup for tracing, metrics, and structured logging.
// [traces-to: SDK]
package observability

import (
	"context"
	"fmt"
	"log/slog"
	"os"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracehttp"
	"go.opentelemetry.io/otel/metric"
	noopmetric "go.opentelemetry.io/otel/metric/noop"
	"go.opentelemetry.io/otel/propagation"
	"go.opentelemetry.io/otel/sdk/resource"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	semconv "go.opentelemetry.io/otel/semconv/v1.24.0"
	"go.opentelemetry.io/otel/trace"
)

// Resources holds the initialized observability resources.
type Resources struct {
	Logger *slog.Logger
	Tracer trace.Tracer
	Meter  metric.Meter
	tp     *sdktrace.TracerProvider
}

// Shutdown gracefully shuts down the trace provider.
func (r *Resources) Shutdown(ctx context.Context) error {
	if r.tp != nil {
		return r.tp.Shutdown(ctx)
	}
	return nil
}

// Option configures observability initialization.
type Option func(*config)

type config struct {
	serviceName    string
	serviceVersion string
	environment    string
}

// WithServiceName sets the service name.
func WithServiceName(name string) Option {
	return func(c *config) { c.serviceName = name }
}

// WithServiceVersion sets the service version.
func WithServiceVersion(version string) Option {
	return func(c *config) { c.serviceVersion = version }
}

// WithEnvironment sets the deployment environment.
func WithEnvironment(env string) Option {
	return func(c *config) { c.environment = env }
}

// Init initializes OTel TracerProvider, propagators, metrics, and slog Logger.
// Returns a Resources struct with Logger, Tracer, and Meter.
// Called once in cmd/main.go.
func Init(ctx context.Context, opts ...Option) (*Resources, error) {
	cfg := &config{
		serviceName:    "unknown",
		serviceVersion: "0.0.0",
		environment:    "development",
	}
	for _, opt := range opts {
		opt(cfg)
	}

	res, err := resource.New(ctx,
		resource.WithAttributes(
			semconv.ServiceNameKey.String(cfg.serviceName),
			semconv.ServiceVersionKey.String(cfg.serviceVersion),
		),
	)
	if err != nil {
		return nil, fmt.Errorf("create resource: %w", err)
	}

	// Set up trace exporter (OTLP HTTP) -- non-fatal if endpoint not available.
	var tp *sdktrace.TracerProvider
	exporter, err := otlptracehttp.New(ctx)
	if err != nil {
		// Fallback: no-op exporter for dev environments.
		tp = sdktrace.NewTracerProvider(
			sdktrace.WithResource(res),
		)
	} else {
		tp = sdktrace.NewTracerProvider(
			sdktrace.WithBatcher(exporter),
			sdktrace.WithResource(res),
		)
	}

	otel.SetTracerProvider(tp)
	otel.SetTextMapPropagator(propagation.NewCompositeTextMapPropagator(
		propagation.TraceContext{},
		propagation.Baggage{},
	))

	// Set up structured logger.
	handler := slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	})
	logger := slog.New(handler).With("service", cfg.serviceName, "env", cfg.environment)
	slog.SetDefault(logger)

	tracer := tp.Tracer(cfg.serviceName)
	meter := noopmetric.NewMeterProvider().Meter(cfg.serviceName)

	return &Resources{
		Logger: logger,
		Tracer: tracer,
		Meter:  meter,
		tp:     tp,
	}, nil
}

// TracerFromContext returns a tracer for the given instrumentation name.
func TracerFromContext(_ context.Context, name string) trace.Tracer {
	return otel.Tracer(name)
}
