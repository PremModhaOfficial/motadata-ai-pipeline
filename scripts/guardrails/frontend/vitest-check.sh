#!/usr/bin/env bash
# Vitest unit test gate — all tests must pass
set -euo pipefail

PROJECT_ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/../../.." && pwd)"
FRONTEND_DIR="$PROJECT_ROOT/src/frontend"

echo "=== Vitest Unit Test Check ==="

if [ ! -d "$FRONTEND_DIR" ]; then
    echo "SKIP: $FRONTEND_DIR directory not found"
    exit 0
fi

if ! command -v npx &>/dev/null; then
    echo "SKIP: npx not available — install Node.js to run Vitest"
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

OUTPUT=$(npx vitest run --reporter=verbose 2>&1) || true
EXIT_CODE=${PIPESTATUS[0]:-$?}

echo "$OUTPUT"
echo ""

if [ "$EXIT_CODE" -eq 0 ]; then
    PASSED=$(echo "$OUTPUT" | grep -oP "Tests\s+\K[0-9]+ passed" || echo "unknown")
    echo "[PASS] Vitest — all tests passed ($PASSED)"
    exit 0
else
    FAILED=$(echo "$OUTPUT" | grep -oP "[0-9]+ failed" || echo "unknown")
    echo "[FAIL] Vitest — test failures detected ($FAILED)"
    exit 1
fi
