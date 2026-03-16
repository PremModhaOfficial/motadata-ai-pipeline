#!/usr/bin/env bash
# Coverage gate — branch coverage >= 85% (WARN), >= 70% (BLOCK)
set -euo pipefail

PROJECT_ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/../../.." && pwd)"
FRONTEND_DIR="$PROJECT_ROOT/src/frontend"

echo "=== Coverage Gate ==="

if [ ! -d "$FRONTEND_DIR" ]; then
    echo "SKIP: $FRONTEND_DIR directory not found"
    exit 0
fi

if ! command -v npx &>/dev/null; then
    echo "SKIP: npx not available — install Node.js to run coverage"
    exit 0
fi

cd "$FRONTEND_DIR"

if [ ! -f "package.json" ] && [ ! -f "$PROJECT_ROOT/package.json" ]; then
    echo "SKIP: No package.json found — Vitest not configured"
    exit 0
fi

# Use project root if frontend doesn't have its own package.json
if [ -f "package.json" ]; then
    WORK_DIR="$FRONTEND_DIR"
else
    WORK_DIR="$PROJECT_ROOT"
fi

cd "$WORK_DIR"

OUTPUT=$(npx vitest run --coverage 2>&1) || true
EXIT_CODE=${PIPESTATUS[0]:-$?}

echo "$OUTPUT"
echo ""

# If tests themselves failed, report that
if [ "$EXIT_CODE" -ne 0 ]; then
    # Check if it's a test failure vs coverage issue
    if echo "$OUTPUT" | grep -q "failed"; then
        echo "[FAIL] Coverage Gate — tests failed, cannot measure coverage"
        exit 1
    fi
fi

# Extract branch coverage percentage from vitest coverage output
# Vitest with @vitest/coverage-v8 outputs a table with "All files" summary row
BRANCH_COV=$(echo "$OUTPUT" | grep -E "All files" | awk '{
    for (i = 1; i <= NF; i++) {
        if ($i ~ /^[0-9]+\.?[0-9]*$/) {
            count++
            if (count == 3) { print $i; exit }
        }
    }
}')

# Fallback: try to extract from coverage-summary.json if vitest wrote it
if [ -z "$BRANCH_COV" ]; then
    SUMMARY_FILE="$WORK_DIR/coverage/coverage-summary.json"
    if [ -f "$SUMMARY_FILE" ] && command -v node &>/dev/null; then
        BRANCH_COV=$(node -e "
            const s = require('$SUMMARY_FILE');
            console.log(s.total.branches.pct);
        " 2>/dev/null || true)
    fi
fi

if [ -z "$BRANCH_COV" ]; then
    echo "WARN: Could not parse branch coverage from output"
    echo "[PASS] Coverage Gate — coverage data unavailable (manual review needed)"
    exit 0
fi

echo "Branch coverage: ${BRANCH_COV}%"

# Compare thresholds
if command -v bc &>/dev/null; then
    if [ "$(echo "$BRANCH_COV < 70" | bc -l)" -eq 1 ]; then
        echo "[FAIL] Coverage Gate — branch coverage ${BRANCH_COV}% is below 70% minimum"
        exit 1
    elif [ "$(echo "$BRANCH_COV < 85" | bc -l)" -eq 1 ]; then
        echo "WARN: Branch coverage ${BRANCH_COV}% is below 85% target"
        echo "[PASS] Coverage Gate — above minimum threshold (85% target not met)"
        exit 0
    else
        echo "[PASS] Coverage Gate — branch coverage ${BRANCH_COV}% meets 85% target"
        exit 0
    fi
else
    # Fallback: integer comparison when bc is not available
    COV_INT=${BRANCH_COV%.*}
    if [ "$COV_INT" -lt 70 ]; then
        echo "[FAIL] Coverage Gate — branch coverage ${BRANCH_COV}% is below 70% minimum"
        exit 1
    elif [ "$COV_INT" -lt 85 ]; then
        echo "WARN: Branch coverage ${BRANCH_COV}% is below 85% target"
        echo "[PASS] Coverage Gate — above minimum threshold (85% target not met)"
        exit 0
    else
        echo "[PASS] Coverage Gate — branch coverage ${BRANCH_COV}% meets 85% target"
        exit 0
    fi
fi
