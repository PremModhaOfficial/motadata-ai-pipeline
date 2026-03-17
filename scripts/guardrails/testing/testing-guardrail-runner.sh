#!/usr/bin/env bash
set -uo pipefail
echo "========================================"
echo "  Testing Phase Guardrail Runner"
echo "========================================"
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
REPORT="docs/testing/reviews/guardrail-report.md"
mkdir -p "$(dirname "$REPORT")"
echo "# Testing Guardrail Report" > "$REPORT"
echo "" >> "$REPORT"
echo "| Gate | Result |" >> "$REPORT"
echo "|------|--------|" >> "$REPORT"
TOTAL=0
PASSED=0
FAILED=0
SKIPPED=0
for script in "$SCRIPT_DIR"/unit-test-gate.sh \
              "$SCRIPT_DIR"/coverage-gate.sh \
              "$SCRIPT_DIR"/integration-test-gate.sh \
              "$SCRIPT_DIR"/contract-test-gate.sh \
              "$SCRIPT_DIR"/performance-gate.sh \
              "$SCRIPT_DIR"/security-scan-gate.sh \
              "$SCRIPT_DIR"/fuzz-gate.sh \
              "$SCRIPT_DIR"/goroutine-leak-gate.sh \
              "$SCRIPT_DIR"/flaky-detector.sh \
              "$SCRIPT_DIR"/tenant-isolation-gate.sh \
              "$SCRIPT_DIR"/migration-test-gate.sh \
              "$SCRIPT_DIR"/mutation-score-gate.sh \
              "$SCRIPT_DIR"/traceability-gate.sh \
              "$SCRIPT_DIR"/observability-test-gate.sh; do
  NAME=$(basename "$script" .sh)
  TOTAL=$((TOTAL + 1))
  echo ""
  echo "--- Running: $NAME ---"
  OUTPUT=$(bash "$script" 2>&1) || true
  if echo "$OUTPUT" | grep -q "^FAIL:"; then
    echo "| $NAME | FAIL |" >> "$REPORT"
    FAILED=$((FAILED + 1))
  elif echo "$OUTPUT" | grep -q "^SKIP:"; then
    echo "| $NAME | SKIP |" >> "$REPORT"
    SKIPPED=$((SKIPPED + 1))
  else
    echo "| $NAME | PASS |" >> "$REPORT"
    PASSED=$((PASSED + 1))
  fi
  echo "$OUTPUT"
done
echo "" >> "$REPORT"
echo "**Summary:** $PASSED passed, $FAILED failed, $SKIPPED skipped out of $TOTAL gates" >> "$REPORT"
echo ""
echo "========================================"
echo "  Results: $PASSED PASS / $FAILED FAIL / $SKIPPED SKIP (of $TOTAL)"
echo "========================================"
if [ $FAILED -gt 0 ]; then echo "GUARDRAIL FAILURES — see $REPORT"; exit 1; fi
echo "All guardrails passed"
exit 0
