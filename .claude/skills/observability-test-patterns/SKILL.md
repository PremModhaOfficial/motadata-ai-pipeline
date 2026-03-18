---
name: observability-test-patterns
description: >
  OpenTelemetry test patterns for verifying trace propagation, metric
  emission, log correlation, and tenant_id context flow. Covers in-memory
  exporters, span matchers, and NATS header propagation tests.
  Keywords: OpenTelemetry, OTel, traces, metrics, logs, testing,
  in-memory exporter, span, tenant_id, SOC2, observability, correlation.
---

# Observability Test Patterns

Patterns for verifying OpenTelemetry instrumentation correctness in Go
microservices. SOC2 compliance requires tenant_id in all telemetry signals.

## When to Use
- When writing tests for OTel trace propagation
- When verifying metric emission (counters, histograms)
- When testing log correlation (trace_id, span_id in structured logs)
- When testing cross-service context propagation via NATS headers
- Used by: testing-lead, unit-test-agent, integration-test-agent, observability-test-agent

## Origin
Feedback run-2: No agent was assigned observability tests. OTel trace
propagation with tenant_id is a SOC2 audit trail requirement. Guardrail
GV-002 flagged src/tests/observability/ as missing.

## In-Memory Trace Exporter Setup

```go
import (
    "go.opentelemetry.io/otel/sdk/trace"
    "go.opentelemetry.io/otel/sdk/trace/tracetest"
)

func setupTestTracer(t *testing.T) (*tracetest.InMemoryExporter, *trace.TracerProvider) {
    t.Helper()
    exporter := tracetest.NewInMemoryExporter()
    tp := trace.NewTracerProvider(
        trace.WithSyncer(exporter),
    )
    t.Cleanup(func() {
        _ = tp.Shutdown(context.Background())
    })
    return exporter, tp
}
```

## Trace Propagation Tests

```go
func TestHandlerCreatesSpan(t *testing.T) {
    exporter, tp := setupTestTracer(t)
    tracer := tp.Tracer("test")

    ctx, span := tracer.Start(context.Background(), "test-operation")
    // ... invoke handler with ctx ...
    span.End()

    spans := exporter.GetSpans()
    require.NotEmpty(t, spans)
    assert.Equal(t, "test-operation", spans[0].Name)
}
```

## Tenant ID in Span Attributes

```go
func TestSpanContainsTenantID(t *testing.T) {
    exporter, tp := setupTestTracer(t)
    tracer := tp.Tracer("identity-service")

    ctx := tenant.WithTenantID(context.Background(), "tenant-123")
    ctx, span := tracer.Start(ctx, "user.create")
    span.SetAttributes(attribute.String("tenant_id", "tenant-123"))
    span.End()

    spans := exporter.GetSpans()
    require.Len(t, spans, 1)

    attrs := spans[0].Attributes
    found := false
    for _, a := range attrs {
        if string(a.Key) == "tenant_id" {
            assert.Equal(t, "tenant-123", a.Value.AsString())
            found = true
        }
    }
    assert.True(t, found, "tenant_id attribute missing from span")
}
```

## NATS Header Context Propagation

```go
func TestNATSHeaderPropagation(t *testing.T) {
    // Verify trace context is injected into NATS message headers
    exporter, tp := setupTestTracer(t)
    tracer := tp.Tracer("test")

    ctx, span := tracer.Start(context.Background(), "publish")
    defer span.End()

    headers := nats.Header{}
    // Inject trace context into NATS headers
    otel.GetTextMapPropagator().Inject(ctx, propagation.HeaderCarrier(headers))

    assert.NotEmpty(t, headers.Get("Traceparent"), "traceparent header should be set")

    // Verify consumer can extract context
    extractedCtx := otel.GetTextMapPropagator().Extract(
        context.Background(),
        propagation.HeaderCarrier(headers),
    )
    extractedSpan := oteltrace.SpanFromContext(extractedCtx)
    assert.Equal(t, span.SpanContext().TraceID(), extractedSpan.SpanContext().TraceID())
}
```

## Log Correlation Tests

```go
func TestLogContainsTraceID(t *testing.T) {
    var buf bytes.Buffer
    logger := slog.New(slog.NewJSONHandler(&buf, nil))

    exporter, tp := setupTestTracer(t)
    tracer := tp.Tracer("test")
    ctx, span := tracer.Start(context.Background(), "test-op")
    defer span.End()

    // Log with trace context
    traceID := span.SpanContext().TraceID().String()
    logger.InfoContext(ctx, "test message",
        "trace_id", traceID,
        "span_id", span.SpanContext().SpanID().String(),
    )

    logged := buf.String()
    assert.Contains(t, logged, traceID)
}
```

## Test Fixtures

```go
// SpanMatcher helps assert span properties in tests
type SpanMatcher struct {
    Name       string
    Attributes map[string]string
}

func AssertSpanExists(t *testing.T, spans []tracetest.SpanStub, matcher SpanMatcher) {
    t.Helper()
    for _, s := range spans {
        if s.Name == matcher.Name {
            for k, v := range matcher.Attributes {
                for _, a := range s.Attributes {
                    if string(a.Key) == k {
                        assert.Equal(t, v, a.Value.AsString(),
                            "span %s attribute %s mismatch", matcher.Name, k)
                    }
                }
            }
            return
        }
    }
    t.Errorf("span %q not found", matcher.Name)
}
```
