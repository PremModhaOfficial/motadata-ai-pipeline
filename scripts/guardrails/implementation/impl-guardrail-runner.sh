#!/usr/bin/env bash
# Master guardrail runner for implementation phase
set -uo pipefail
SCRIPT_DIR="$(cd "$(dirname "$0")" && pwd)"
PROJECT_ROOT="$(cd "$SCRIPT_DIR/../../.." && pwd)"
REPORT="$PROJECT_ROOT/docs/implementation/reviews/guardrail-report.md"
TIMESTAMP=$(date -u +"%Y-%m-%dT%H:%M:%SZ")

CHECKS=(
    "import-path-check:Import Path Validation"
    "gosum-check:go.sum Existence"
    "compile-check:Compilation Gate"
    "lint-check:Lint Gate"
    "test-check:Unit Test Gate"
    "coverage-check:Coverage Threshold"
    "security-scan:Security Scan (SAST)"
    "secret-scan:Secret Scanner"
    "license-check:License Compliance"
    "migration-check:Migration Reversibility"
    "migration-collision-check:Migration Table Collision"
    "docker-build-check:Docker Build Context"
    "nats-streams-check:NATS Stream Provisioning"
    "dev-mode-check:Dev-Mode Readiness"
    "otel-check:OTel Instrumentation"
    "story-completion-check:Story Completion (Rule #16)"
    "design-impl-traceability-check:Design-Impl Traceability"
    "requirements-traceability-check:Requirements Traceability"
    "frontend-api-alignment-check:Frontend API Alignment"
    "frontend-stub-detection-check:Frontend Stub Detection"
    "i18n-completeness-check:i18n Translation Completeness"
    "frontend-test-coverage-check:Frontend Test Coverage"
)

PASS=0
FAIL=0
WARN=0
RESULTS=""

for check_entry in "${CHECKS[@]}"; do
    script="${check_entry%%:*}"
    label="${check_entry#*:}"
    echo "Running: $label..."
    OUTPUT=$("$SCRIPT_DIR/${script}.sh" 2>&1)
    EXIT_CODE=$?
    if [[ $EXIT_CODE -eq 0 ]]; then
        if echo "$OUTPUT" | grep -q "WARN:"; then
            STATUS="WARN"
            WARN=$((WARN + 1))
        else
            STATUS="PASS"
            PASS=$((PASS + 1))
        fi
    else
        STATUS="FAIL"
        FAIL=$((FAIL + 1))
    fi
    RESULTS+="| $label | $STATUS |\n"
    echo "  → $STATUS"
done

OVERALL="PASS"
if [[ $FAIL -gt 0 ]]; then OVERALL="FAIL"; fi

mkdir -p "$(dirname "$REPORT")"
cat > "$REPORT" << EOF
# Implementation Guardrail Report

Generated: $TIMESTAMP

## Summary

- **Overall**: $OVERALL
- **Passed**: $PASS
- **Failed**: $FAIL
- **Warnings**: $WARN

## Results

| Check | Status |
|-------|--------|
$(echo -e "$RESULTS")

## Details

Run individual checks for detailed output:
\`\`\`bash
bash scripts/guardrails/implementation/<check-name>.sh
\`\`\`
EOF

echo ""
echo "========================================="
echo "  Guardrail Results: $PASS PASS / $FAIL FAIL / $WARN WARN"
echo "  Overall: $OVERALL"
echo "  Report: $REPORT"
echo "========================================="

if [[ $FAIL -gt 0 ]]; then exit 1; fi
exit 0
