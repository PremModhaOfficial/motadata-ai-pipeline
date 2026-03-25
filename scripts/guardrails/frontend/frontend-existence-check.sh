#!/usr/bin/env bash
# frontend-existence-check.sh — Verifies frontend is implemented when designs exist
#
# If detailed design phase produced frontend artifacts (docs/detailed-design/frontend/),
# then the implementation phase MUST have produced frontend code (src/frontend/src/).
# This prevents the pipeline from completing backend-only when frontend is in scope.
#
# PASS: Frontend code exists with real components and test files
# FAIL: Frontend designs exist but code is missing or has no tests

set -euo pipefail

DESIGN_DIR="docs/detailed-design/frontend"
CODE_DIR="src/frontend/src"
FAIL_COUNT=0

echo "[frontend-existence] Checking frontend implementation completeness..."

# Check 1: Do frontend design artifacts exist?
if [ ! -d "$DESIGN_DIR" ]; then
    echo "  SKIP: No frontend design artifacts found — frontend not in scope"
    exit 0
fi

DESIGN_FILES=$(find "$DESIGN_DIR" -type f | wc -l)
echo "  Found ${DESIGN_FILES} frontend design files"

# Check 2: Does frontend source code exist?
if [ ! -d "$CODE_DIR" ]; then
    echo "  FAIL: Frontend designs exist (${DESIGN_FILES} files) but src/frontend/src/ does NOT exist"
    echo "        Implementation phase skipped frontend waves (1F, 2AF, 2B frontend)"
    exit 1
fi

# Check 3: Count real component files (not just config)
TSX_COUNT=$(find "$CODE_DIR" -name "*.tsx" | wc -l)
TS_COUNT=$(find "$CODE_DIR" -name "*.ts" -not -name "*.test.ts" -not -name "*.spec.ts" -not -name "*.d.ts" | wc -l)
echo "  Found ${TSX_COUNT} TSX files, ${TS_COUNT} TS files"

if [ "$TSX_COUNT" -lt 5 ]; then
    echo "  FAIL: Only ${TSX_COUNT} TSX files — frontend is scaffold-only, not implemented"
    FAIL_COUNT=$((FAIL_COUNT + 1))
fi

# Check 4: Do page components exist?
PAGE_COUNT=$(find "$CODE_DIR" -path "*/pages/*.tsx" | wc -l)
echo "  Found ${PAGE_COUNT} page components"
if [ "$PAGE_COUNT" -lt 3 ]; then
    echo "  FAIL: Only ${PAGE_COUNT} page components — major features not implemented"
    FAIL_COUNT=$((FAIL_COUNT + 1))
fi

# Check 5: Do test files exist?
TEST_COUNT=$(find "$CODE_DIR" -name "*.test.tsx" -o -name "*.test.ts" -o -name "*.spec.tsx" -o -name "*.spec.ts" | wc -l)
echo "  Found ${TEST_COUNT} test files"
if [ "$TEST_COUNT" -eq 0 ]; then
    echo "  FAIL: Zero frontend test files — testing phase must include frontend-test-generator"
    FAIL_COUNT=$((FAIL_COUNT + 1))
fi

# Check 6: Does api-client.ts exist?
if [ ! -f "$CODE_DIR/services/api-client.ts" ]; then
    echo "  FAIL: api-client.ts missing — no API communication layer"
    FAIL_COUNT=$((FAIL_COUNT + 1))
else
    echo "  PASS: api-client.ts exists"
fi

# Check 7: Does router config exist?
if find "$CODE_DIR" -name "router.tsx" -o -name "router.ts" | grep -q .; then
    echo "  PASS: Router configuration exists"
else
    echo "  FAIL: No router configuration found"
    FAIL_COUNT=$((FAIL_COUNT + 1))
fi

# Check 8: Does package.json exist with dependencies?
if [ -f "src/frontend/package.json" ]; then
    echo "  PASS: package.json exists"
else
    echo "  FAIL: package.json missing"
    FAIL_COUNT=$((FAIL_COUNT + 1))
fi

echo ""
if [ "$FAIL_COUNT" -gt 0 ]; then
    echo "[frontend-existence] FAIL: ${FAIL_COUNT} checks failed — frontend implementation incomplete"
    exit 1
else
    echo "[frontend-existence] PASS: Frontend implementation exists and is complete"
    exit 0
fi
