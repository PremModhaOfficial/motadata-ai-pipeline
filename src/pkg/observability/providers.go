// Package observability — OTel provider initialization.
// [traces-to: ALL]
package observability

import (
	"context"
	"fmt"

	"go.opentelemetry.io/otel/exporters/otlp/otlpmetric/otlpmetrichttp"
	"go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracehttp"
	sdkmetric "go.opentelemetry.io/otel/sdk/metric"
	"go.opentelemetry.io/otel/sdk/resource"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
)

// initProviders creates trace and metric providers with OTLP HTTP exporters.
func initProviders(
	ctx context.Context,
	cfg *initConfig,
	res *resource.Resource,
) (*sdktrace.TracerProvider, *sdkmetric.MeterProvider, []func(context.Context) error, error) {
	var shutdownFns []func(context.Context) error

	// Trace exporter
	traceOpts := []otlptracehttp.Option{}
	if cfg.otlpEndpoint != "" {
		traceOpts = append(traceOpts, otlptracehttp.WithEndpoint(cfg.otlpEndpoint))
	}
	if cfg.devMode {
		traceOpts = append(traceOpts, otlptracehttp.WithInsecure())
	}

	traceExporter, err := otlptracehttp.New(ctx, traceOpts...)
	if err != nil {
		return nil, nil, nil, fmt.Errorf("trace exporter: %w", err)
	}

	tp := sdktrace.NewTracerProvider(
		sdktrace.WithBatcher(traceExporter),
		sdktrace.WithResource(res),
	)
	shutdownFns = append(shutdownFns, tp.Shutdown)

	// Metric exporter
	metricOpts := []otlpmetrichttp.Option{}
	if cfg.otlpEndpoint != "" {
		metricOpts = append(metricOpts, otlpmetrichttp.WithEndpoint(cfg.otlpEndpoint))
	}
	if cfg.devMode {
		metricOpts = append(metricOpts, otlpmetrichttp.WithInsecure())
	}

	metricExporter, err := otlpmetrichttp.New(ctx, metricOpts...)
	if err != nil {
		tp.Shutdown(ctx) //nolint:errcheck
		return nil, nil, nil, fmt.Errorf("metric exporter: %w", err)
	}

	mp := sdkmetric.NewMeterProvider(
		sdkmetric.WithReader(sdkmetric.NewPeriodicReader(metricExporter)),
		sdkmetric.WithResource(res),
	)
	shutdownFns = append(shutdownFns, mp.Shutdown)

	return tp, mp, shutdownFns, nil
}
