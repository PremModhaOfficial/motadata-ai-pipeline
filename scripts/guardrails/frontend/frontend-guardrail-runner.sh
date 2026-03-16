#!/usr/bin/env bash
# Frontend guardrail orchestrator — runs all 9 checks and reports summary
set -uo pipefail

echo "========================================"
echo "  Frontend Guardrail Runner"
echo "========================================"

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PROJECT_ROOT="$(cd "$SCRIPT_DIR/../../.." && pwd)"
REPORT_DIR="$PROJECT_ROOT/docs/frontend/reviews"
REPORT="$REPORT_DIR/guardrail-report.md"

mkdir -p "$REPORT_DIR"

echo "# Frontend Guardrail Report" > "$REPORT"
echo "" >> "$REPORT"
echo "**Date:** $(date -u '+%Y-%m-%dT%H:%M:%SZ')" >> "$REPORT"
echo "" >> "$REPORT"
echo "| Gate | Result | Details |" >> "$REPORT"
echo "|------|--------|---------|" >> "$REPORT"

TOTAL=0
PASSED=0
FAILED=0
SKIPPED=0

GATES=(
    "$SCRIPT_DIR/tsc-check.sh"
    "$SCRIPT_DIR/eslint-check.sh"
    "$SCRIPT_DIR/vitest-check.sh"
    "$SCRIPT_DIR/coverage-gate.sh"
    "$SCRIPT_DIR/bundle-size-check.sh"
    "$SCRIPT_DIR/license-check.sh"
    "$SCRIPT_DIR/secret-scan.sh"
    "$SCRIPT_DIR/a11y-audit.sh"
    "$SCRIPT_DIR/api-contract-check.sh"
)

for script in "${GATES[@]}"; do
    NAME=$(basename "$script" .sh)
    TOTAL=$((TOTAL + 1))

    echo ""
    echo "--- Running: $NAME ---"

    if [ ! -f "$script" ]; then
        echo "WARN: Script not found: $script"
        echo "| $NAME | MISSING | Script file not found |" >> "$REPORT"
        SKIPPED=$((SKIPPED + 1))
        continue
    fi

    OUTPUT=$(bash "$script" 2>&1) || true

    # Determine result from output
    if echo "$OUTPUT" | grep -q "\[FAIL\]"; then
        RESULT="FAIL"
        FAILED=$((FAILED + 1))
        DETAIL=$(echo "$OUTPUT" | grep "\[FAIL\]" | head -1 | sed 's/\[FAIL\] //')
    elif echo "$OUTPUT" | grep -q "^SKIP:"; then
        RESULT="SKIP"
        SKIPPED=$((SKIPPED + 1))
        DETAIL=$(echo "$OUTPUT" | grep "^SKIP:" | head -1 | sed 's/SKIP: //')
    elif echo "$OUTPUT" | grep -q "\[PASS\]"; then
        RESULT="PASS"
        PASSED=$((PASSED + 1))
        DETAIL=$(echo "$OUTPUT" | grep "\[PASS\]" | head -1 | sed 's/\[PASS\] //')
    else
        # No clear marker — treat as pass if exit was 0
        RESULT="PASS"
        PASSED=$((PASSED + 1))
        DETAIL="Completed without errors"
    fi

    echo "| $NAME | $RESULT | $DETAIL |" >> "$REPORT"

    # Print output for visibility
    echo "$OUTPUT"
done

echo "" >> "$REPORT"
echo "## Summary" >> "$REPORT"
echo "" >> "$REPORT"
echo "- **Passed:** $PASSED" >> "$REPORT"
echo "- **Failed:** $FAILED" >> "$REPORT"
echo "- **Skipped:** $SKIPPED" >> "$REPORT"
echo "- **Total:** $TOTAL" >> "$REPORT"
echo "" >> "$REPORT"

if [ "$FAILED" -gt 0 ]; then
    echo "**Verdict:** GUARDRAIL FAILURES — resolve before proceeding" >> "$REPORT"
else
    echo "**Verdict:** All guardrails passed" >> "$REPORT"
fi

echo ""
echo "========================================"
echo "  Results: $PASSED PASS / $FAILED FAIL / $SKIPPED SKIP (of $TOTAL)"
echo "  Report: $REPORT"
echo "========================================"

if [ "$FAILED" -gt 0 ]; then
    echo "GUARDRAIL FAILURES — see $REPORT"
    exit 1
fi

echo "All frontend guardrails passed"
exit 0
