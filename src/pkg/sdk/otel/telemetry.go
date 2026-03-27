// Package otel provides OpenTelemetry initialization and NATS handler middleware
// for distributed tracing and metrics collection.
// [traces-to: sdk]
package otel

import (
	"context"
	"fmt"
	"time"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracehttp"
	"go.opentelemetry.io/otel/propagation"
	"go.opentelemetry.io/otel/sdk/resource"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	semconv "go.opentelemetry.io/otel/semconv/v1.24.0"
	"go.opentelemetry.io/otel/trace"
)

// Telemetry holds initialized OTel providers.
type Telemetry struct {
	TracerProvider *sdktrace.TracerProvider
}

// TelemetryOption configures telemetry initialization.
type TelemetryOption func(*telemetryConfig)

type telemetryConfig struct {
	endpoint    string
	environment string
	version     string
	insecure    bool
}

func defaultTelemetryConfig() *telemetryConfig {
	return &telemetryConfig{
		endpoint:    "otel-collector.observability.svc.cluster.local:4318",
		environment: "production",
		version:     "0.1.0",
		insecure:    false,
	}
}

// WithEndpoint sets the OTel collector endpoint.
func WithEndpoint(endpoint string) TelemetryOption {
	return func(c *telemetryConfig) {
		c.endpoint = endpoint
	}
}

// WithEnvironment sets the deployment environment attribute.
func WithEnvironment(env string) TelemetryOption {
	return func(c *telemetryConfig) {
		c.environment = env
	}
}

// WithVersion sets the service version attribute.
func WithVersion(version string) TelemetryOption {
	return func(c *telemetryConfig) {
		c.version = version
	}
}

// WithInsecure disables TLS for the exporter connection (dev mode).
func WithInsecure() TelemetryOption {
	return func(c *telemetryConfig) {
		c.insecure = true
	}
}

// NewTelemetry initializes OTLP exporters pointing to the OTel Collector.
// Uses resource.New instead of resource.Merge to avoid schema URL conflicts (LP-2).
func NewTelemetry(ctx context.Context, serviceName string, opts ...TelemetryOption) (*Telemetry, error) {
	cfg := defaultTelemetryConfig()
	for _, o := range opts {
		o(cfg)
	}

	// Build resource without resource.Default() to avoid schema URL conflict (LP-2).
	res, err := resource.New(ctx,
		resource.WithAttributes(
			semconv.ServiceNameKey.String(serviceName),
			semconv.ServiceVersionKey.String(cfg.version),
			semconv.DeploymentEnvironmentKey.String(cfg.environment),
		),
	)
	if err != nil {
		return nil, fmt.Errorf("create otel resource: %w", err)
	}

	// Trace exporter.
	exporterOpts := []otlptracehttp.Option{
		otlptracehttp.WithEndpoint(cfg.endpoint),
	}
	if cfg.insecure {
		exporterOpts = append(exporterOpts, otlptracehttp.WithInsecure())
	}

	traceExporter, err := otlptracehttp.New(ctx, exporterOpts...)
	if err != nil {
		return nil, fmt.Errorf("create trace exporter: %w", err)
	}

	tp := sdktrace.NewTracerProvider(
		sdktrace.WithBatcher(traceExporter),
		sdktrace.WithResource(res),
		sdktrace.WithSampler(sdktrace.AlwaysSample()),
	)

	// Set global providers.
	otel.SetTracerProvider(tp)
	otel.SetTextMapPropagator(propagation.NewCompositeTextMapPropagator(
		propagation.TraceContext{},
		propagation.Baggage{},
	))

	return &Telemetry{
		TracerProvider: tp,
	}, nil
}

// Shutdown gracefully flushes and shuts down providers.
func (t *Telemetry) Shutdown(ctx context.Context) error {
	shutdownCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	if t.TracerProvider != nil {
		if err := t.TracerProvider.Shutdown(shutdownCtx); err != nil {
			return fmt.Errorf("shutdown tracer provider: %w", err)
		}
	}
	return nil
}

// Tracer returns a named tracer from the global provider.
func Tracer(name string) trace.Tracer {
	return otel.Tracer(name)
}
