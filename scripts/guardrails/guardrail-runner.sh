#!/bin/bash
# Master guardrail runner — executes all validation scripts
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
REPORT_FILE="docs/detailed-design/reviews/guardrail-script-report.md"
PASS_COUNT=0
FAIL_COUNT=0

echo "# Automated Guardrail Script Report" > "$REPORT_FILE"
echo "Generated: $(date -u +%Y-%m-%dT%H:%M:%SZ)" >> "$REPORT_FILE"
echo "" >> "$REPORT_FILE"

run_check() {
    local name="$1"
    local script="$2"
    echo "Running: $name..."
    local output
    if output=$(bash "$script" 2>&1); then
        echo "## PASS: $name" >> "$REPORT_FILE"
        echo "" >> "$REPORT_FILE"
        echo "$output" >> "$REPORT_FILE"
        echo "" >> "$REPORT_FILE"
        PASS_COUNT=$((PASS_COUNT + 1))
    else
        echo "## FAIL: $name" >> "$REPORT_FILE"
        echo "" >> "$REPORT_FILE"
        echo "$output" >> "$REPORT_FILE"
        echo "" >> "$REPORT_FILE"
        FAIL_COUNT=$((FAIL_COUNT + 1))
    fi
}

run_check "Naming Conventions" "$SCRIPT_DIR/naming-conventions.sh"
run_check "Schema Completeness" "$SCRIPT_DIR/validate-schemas.sh"
run_check "Dependency Cycles" "$SCRIPT_DIR/dependency-cycles.sh"
run_check "Tenant Isolation" "$SCRIPT_DIR/tenant-isolation-check.sh"

echo "" >> "$REPORT_FILE"
echo "---" >> "$REPORT_FILE"
echo "## Summary: $PASS_COUNT passed, $FAIL_COUNT failed" >> "$REPORT_FILE"

echo "Guardrail report written to $REPORT_FILE"
echo "Results: $PASS_COUNT passed, $FAIL_COUNT failed"
[ "$FAIL_COUNT" -eq 0 ] || exit 1
