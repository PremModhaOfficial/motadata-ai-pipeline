#!/usr/bin/env bash
# frontend-test-coverage-check.sh — Verifies frontend test file existence and coverage ratio
#
# Checks:
#   1. Test files exist for frontend features
#   2. Test-to-component ratio is reasonable
#   3. Every feature directory with pages has at least one test
#   4. Critical components (forms, dialogs) have tests
#
# PASS: Test coverage ratio ≥ 50% and no feature without tests
# FAIL: Coverage below threshold or features missing tests entirely

set -euo pipefail

PROJECT_ROOT="${1:-.}"
FRONTEND_DIR="$PROJECT_ROOT/src/frontend"

FAIL_COUNT=0
WARN_COUNT=0

echo "[frontend-test-coverage] Checking frontend test coverage..."

if [ ! -d "$FRONTEND_DIR" ]; then
    echo "  SKIP: No frontend directory found"
    exit 0
fi

# Step 1: Count components and pages
COMPONENT_COUNT=$(find "$FRONTEND_DIR" -name "*.tsx" -not -name "*.test.tsx" -not -path "*/test/*" -type f 2>/dev/null | wc -l)
TEST_COUNT=$(find "$FRONTEND_DIR" -name "*.test.tsx" -o -name "*.test.ts" -type f 2>/dev/null | wc -l)

echo "  Component/page files: $COMPONENT_COUNT"
echo "  Test files: $TEST_COUNT"

if [ "$COMPONENT_COUNT" -eq 0 ]; then
    echo "  SKIP: No component files found"
    exit 0
fi

# Calculate ratio
RATIO=0
if [ "$COMPONENT_COUNT" -gt 0 ]; then
    RATIO=$((TEST_COUNT * 100 / COMPONENT_COUNT))
fi
echo "  Test ratio: ${RATIO}% ($TEST_COUNT / $COMPONENT_COUNT)"

if [ "$RATIO" -lt 20 ]; then
    echo "  FAIL: Test ratio ${RATIO}% is critically low (target: ≥50%)"
    FAIL_COUNT=$((FAIL_COUNT + 1))
elif [ "$RATIO" -lt 50 ]; then
    echo "  WARN: Test ratio ${RATIO}% is below target (target: ≥50%)"
    WARN_COUNT=$((WARN_COUNT + 1))
fi

# Step 2: Check each feature directory has at least one test
echo ""
echo "  Checking per-feature test coverage..."

FEATURE_DIRS=$(find "$FRONTEND_DIR/features" -maxdepth 1 -mindepth 1 -type d 2>/dev/null | sort)

if [ -n "$FEATURE_DIRS" ]; then
    while IFS= read -r feature_dir; do
        [ -z "$feature_dir" ] && continue
        FEATURE_NAME=$(basename "$feature_dir")

        # Count pages and components in this feature
        FEATURE_COMPONENTS=$(find "$feature_dir" -name "*.tsx" -not -name "*.test.tsx" -type f 2>/dev/null | wc -l)
        FEATURE_TESTS=$(find "$feature_dir" -name "*.test.tsx" -o -name "*.test.ts" -type f 2>/dev/null | wc -l)

        if [ "$FEATURE_COMPONENTS" -gt 0 ] && [ "$FEATURE_TESTS" -eq 0 ]; then
            echo "  NO TESTS: Feature '$FEATURE_NAME' has $FEATURE_COMPONENTS components but ZERO tests"
            FAIL_COUNT=$((FAIL_COUNT + 1))
        elif [ "$FEATURE_COMPONENTS" -gt 0 ]; then
            F_RATIO=$((FEATURE_TESTS * 100 / FEATURE_COMPONENTS))
            if [ "$F_RATIO" -lt 30 ]; then
                echo "  LOW: Feature '$FEATURE_NAME' — ${F_RATIO}% test coverage ($FEATURE_TESTS / $FEATURE_COMPONENTS)"
                WARN_COUNT=$((WARN_COUNT + 1))
            else
                echo "  OK: Feature '$FEATURE_NAME' — ${F_RATIO}% ($FEATURE_TESTS / $FEATURE_COMPONENTS)"
            fi
        fi

    done <<< "$FEATURE_DIRS"
fi

# Step 3: Check critical components have tests (forms, dialogs)
echo ""
echo "  Checking critical component test coverage..."

CRITICAL_COMPONENTS=$(find "$FRONTEND_DIR" -name "*Dialog.tsx" -o -name "*Form.tsx" -o -name "*Create*.tsx" | \
    grep -v ".test." | sort)

if [ -n "$CRITICAL_COMPONENTS" ]; then
    while IFS= read -r comp; do
        [ -z "$comp" ] && continue
        COMP_NAME=$(basename "$comp" .tsx)
        COMP_DIR=$(dirname "$comp")

        # Look for a matching test file
        TEST_EXISTS=$(find "$COMP_DIR" "$COMP_DIR/__tests__" -name "${COMP_NAME}.test.tsx" -o -name "${COMP_NAME}.test.ts" 2>/dev/null | head -1 || true)
        if [ -z "$TEST_EXISTS" ]; then
            echo "  UNTESTED: Critical component '$COMP_NAME' has no test file"
            WARN_COUNT=$((WARN_COUNT + 1))
        fi

    done <<< "$CRITICAL_COMPONENTS"
fi

echo ""
if [ "$FAIL_COUNT" -gt 0 ]; then
    echo "[frontend-test-coverage] FAIL: $FAIL_COUNT critical test coverage issues"
    echo "  Fix: Add test files for features and critical components with zero coverage"
    exit 1
elif [ "$WARN_COUNT" -gt 0 ]; then
    echo "[frontend-test-coverage] WARN: Tests exist but $WARN_COUNT coverage gaps noted"
    exit 0
else
    echo "[frontend-test-coverage] PASS: Frontend test coverage meets targets"
    exit 0
fi
