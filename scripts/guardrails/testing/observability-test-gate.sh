#!/usr/bin/env bash
# observability-test-gate.sh — Validates observability test coverage exists
set -euo pipefail

RESULT="PASS"
FINDINGS=()
SRC_DIR="${1:-src}"

check_fail() {
    RESULT="FAIL"
    FINDINGS+=("$1")
}

# 1. Observability test files must exist
if [ ! -d "$SRC_DIR/tests/observability" ]; then
    check_fail "BLOCKER: Missing src/tests/observability/ directory"
fi

# 2. Must have trace, metric, logging, and NATS propagation tests
for test_type in trace metrics logging nats_propagation lifecycle; do
    if ! find "$SRC_DIR/tests/observability" -name "${test_type}*_test.go" 2>/dev/null | grep -q .; then
        check_fail "WARNING: Missing ${test_type} test file in src/tests/observability/"
    fi
done

# 3. Tests must use build tag
for test_file in $(find "$SRC_DIR/tests/observability" -name "*_test.go" 2>/dev/null); do
    if ! head -5 "$test_file" | grep -qE '//go:build observability'; then
        check_fail "WARNING: $test_file — missing //go:build observability tag"
    fi
done

# 4. Tests must verify tenant_id
if ! grep -rqE 'tenant_id|tenantID|TenantID' "$SRC_DIR/tests/observability/" 2>/dev/null; then
    check_fail "WARNING: No tenant_id assertions found in observability tests"
fi

echo "=== Observability Test Gate ==="
echo "Result: $RESULT"
if [ ${#FINDINGS[@]} -gt 0 ]; then
    for f in "${FINDINGS[@]}"; do
        echo "  $f"
    done
fi
echo "==============================="
exit $([ "$RESULT" = "PASS" ] && echo 0 || echo 1)
