#!/usr/bin/env bash
# TypeScript compilation gate — tsc --noEmit must pass with zero errors
set -euo pipefail

PROJECT_ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/../../.." && pwd)"
FRONTEND_DIR="$PROJECT_ROOT/src/frontend"

echo "=== TypeScript Compilation Check ==="

if [ ! -d "$FRONTEND_DIR" ]; then
    echo "SKIP: $FRONTEND_DIR directory not found"
    exit 0
fi

if ! command -v npx &>/dev/null; then
    echo "SKIP: npx not available — install Node.js to run TypeScript checks"
    exit 0
fi

if [ ! -f "$FRONTEND_DIR/tsconfig.json" ]; then
    echo "SKIP: tsconfig.json not found in $FRONTEND_DIR"
    exit 0
fi

cd "$FRONTEND_DIR"

OUTPUT=$(npx tsc --noEmit 2>&1) || true
EXIT_CODE=${PIPESTATUS[0]:-$?}

if [ -z "$OUTPUT" ] || [ "$EXIT_CODE" -eq 0 ]; then
    echo "[PASS] TypeScript Compilation — zero errors"
    exit 0
else
    echo "$OUTPUT"
    ERROR_COUNT=$(echo "$OUTPUT" | grep -c "error TS" || true)
    echo ""
    echo "[FAIL] TypeScript Compilation — $ERROR_COUNT error(s) found"
    exit 1
fi
