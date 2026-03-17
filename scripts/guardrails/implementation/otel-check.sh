#!/usr/bin/env bash
# otel-check.sh — Validates OTel instrumentation in all services
# Checks: TracerProvider/MeterProvider init, tenant_id on spans/metrics,
#          NATS trace propagation, no direct Jaeger/Prometheus exports,
#          graceful shutdown of providers
set -euo pipefail

RESULT="PASS"
FINDINGS=()

SRC_DIR="${1:-src}"

check_fail() {
    RESULT="FAIL"
    FINDINGS+=("$1")
}

# 1. Every service cmd/main.go must initialize OTel (TracerProvider or initTelemetry)
for main_file in $(find "$SRC_DIR/services" -path "*/cmd/main.go" 2>/dev/null); do
    svc=$(echo "$main_file" | sed 's|.*/services/\([^/]*\)/.*|\1|')
    if ! grep -qE '(NewTracerProvider|initTelemetry|TracerProvider|otel\.SetTracerProvider)' "$main_file"; then
        check_fail "BLOCKER: $svc — missing TracerProvider initialization in $main_file"
    fi
    if ! grep -qE '(NewMeterProvider|initTelemetry|MeterProvider|otel\.SetMeterProvider)' "$main_file"; then
        check_fail "BLOCKER: $svc — missing MeterProvider initialization in $main_file"
    fi
    # Check graceful shutdown
    if ! grep -qE '(Shutdown|shutdown|tp\.Shutdown|mp\.Shutdown)' "$main_file"; then
        check_fail "WARNING: $svc — no telemetry Shutdown call found in $main_file"
    fi
done

# 2. Observability SDK must exist
if [ ! -d "$SRC_DIR/pkg/observability" ]; then
    check_fail "BLOCKER: Missing pkg/observability/ SDK package"
fi

# 3. No direct Jaeger/Prometheus exports from services (must go through OTel Collector)
for go_file in $(find "$SRC_DIR/services" -name "*.go" 2>/dev/null); do
    if grep -qE 'jaeger\.New|prometheus\.New|jaegerExporter|prometheusExporter' "$go_file"; then
        check_fail "WARNING: $go_file — direct Jaeger/Prometheus exporter; use OTLP via OTel Collector instead"
    fi
done

# 4. NATS publishers must inject trace context
for go_file in $(find "$SRC_DIR" -name "*.go" 2>/dev/null | grep -v _test.go); do
    if grep -qE 'js\.Publish|js\.PublishMsg' "$go_file"; then
        if ! grep -qE '(InjectTraceContext|Inject.*trace|traceparent|otel.*Inject)' "$go_file"; then
            check_fail "WARNING: $go_file — NATS publish without trace context injection"
        fi
    fi
done

# 5. Check tenant_id in span attributes (in application service files)
for go_file in $(find "$SRC_DIR/services" -path "*/application/*.go" -o -path "*/service/*.go" 2>/dev/null | grep -v _test.go); do
    if grep -qE 'tracer\.Start|trace\.Start' "$go_file"; then
        if ! grep -qE 'tenant_id|TenantID' "$go_file"; then
            check_fail "WARNING: $go_file — spans created without tenant_id attribute"
        fi
    fi
done

# 6. Structured logging must use slog (not log or fmt.Println for logging)
for go_file in $(find "$SRC_DIR/services" -name "*.go" 2>/dev/null | grep -v _test.go); do
    if grep -qE '^\s*log\.(Print|Fatal|Panic)' "$go_file"; then
        check_fail "WARNING: $go_file — uses stdlib log package; use slog for structured logging"
    fi
done

# Print results
echo "=== OTel Instrumentation Check ==="
echo "Result: $RESULT"
if [ ${#FINDINGS[@]} -gt 0 ]; then
    for f in "${FINDINGS[@]}"; do
        echo "  $f"
    done
fi
echo "==================================="
exit $([ "$RESULT" = "PASS" ] && echo 0 || echo 1)
