#!/usr/bin/env bash
# otel-instrumentation-check.sh — Guardrail: Verify OTel instrumentation exists
#
# Checks:
# 1. Middleware creates spans (tracer.Start)
# 2. Middleware records metrics (RecordRequest or RecordMetrics)
# 3. Services use OTel logger (zap via observability package, not raw slog in main.go)
# 4. Trace context propagation exists (ExtractTraceContext/InjectTraceContext)
# 5. OTel test files exist
#
# Exit 0 = PASS, Exit 1 = FAIL

set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "$0")" && pwd)"
ROOT_DIR="$(cd "${SCRIPT_DIR}/../.." && pwd)"
SRC_DIR="${ROOT_DIR}/src"
FAIL=0

check() {
  local label="$1"
  local pattern="$2"
  local path="$3"
  local min_count="${4:-1}"

  count=$(grep -r "${pattern}" "${path}" 2>/dev/null | grep -v "_test.go" | grep -v vendor | wc -l || true)
  if [ "${count}" -ge "${min_count}" ]; then
    echo "  ✓ PASS: ${label} (found ${count} occurrences, need ≥${min_count})"
  else
    echo "  ✗ FAIL: ${label} (found ${count} occurrences, need ≥${min_count})"
    FAIL=1
  fi
}

echo "=== OTel Instrumentation Guardrail ==="
echo ""

echo "1. Middleware span creation:"
check "tracer.Start in middleware" "tracer.Start" "${SRC_DIR}/pkg/middleware/"

echo ""
echo "2. Middleware metrics recording:"
check "RecordRequest/RecordMetrics in middleware" "recordMetrics\|RecordRequest" "${SRC_DIR}/pkg/middleware/"

echo ""
echo "3. Trace context propagation:"
check "ExtractTraceContext usage" "ExtractTraceContext" "${SRC_DIR}/pkg/"
check "InjectTraceContext usage" "InjectTraceContext" "${SRC_DIR}/pkg/"

echo ""
echo "4. OTel logger (zap) in service main.go:"
check "zap logger in services" "providers.Logger" "${SRC_DIR}/services/" 4
check "SlogLogger bridge" "providers.SlogLogger" "${SRC_DIR}/services/" 4

echo ""
echo "5. ServiceMetrics initialization in services:"
check "NewServiceMetrics in services" "NewServiceMetrics" "${SRC_DIR}/services/" 4

echo ""
echo "6. OTel test coverage:"
otel_tests=$(find "${SRC_DIR}" -name "*otel*_test.go" -o -name "*trace*_test.go" -o -name "*observability*_test.go" 2>/dev/null | wc -l || true)
if [ "${otel_tests}" -ge 1 ]; then
  echo "  ✓ PASS: OTel test files exist (found ${otel_tests})"
else
  echo "  ✗ FAIL: No OTel test files found (need ≥1 matching *otel*_test.go or *observability*_test.go)"
  FAIL=1
fi

echo ""
echo "7. No raw slog in service main.go (must use zap via observability):"
raw_slog=$(grep -r '"log/slog"' ${SRC_DIR}/services/*/cmd/ ${SRC_DIR}/gateway/cmd/ 2>/dev/null | wc -l || true)
if [ "${raw_slog}" -eq 0 ]; then
  echo "  ✓ PASS: No raw slog imports in service entry points"
else
  echo "  ✗ FAIL: Found ${raw_slog} raw slog imports in service main.go files"
  grep -r '"log/slog"' ${SRC_DIR}/services/*/cmd/ ${SRC_DIR}/gateway/cmd/ 2>/dev/null || true
  FAIL=1
fi

echo ""
if [ "${FAIL}" -eq 0 ]; then
  echo "=== ALL CHECKS PASSED ==="
else
  echo "=== SOME CHECKS FAILED ==="
fi

exit ${FAIL}
