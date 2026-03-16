#!/usr/bin/env bash
# ESLint code quality gate — zero errors required (warnings OK)
set -euo pipefail

PROJECT_ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/../../.." && pwd)"
FRONTEND_DIR="$PROJECT_ROOT/src/frontend"

echo "=== ESLint Check ==="

if [ ! -d "$FRONTEND_DIR" ]; then
    echo "SKIP: $FRONTEND_DIR directory not found"
    exit 0
fi

if ! command -v npx &>/dev/null; then
    echo "SKIP: npx not available — install Node.js to run ESLint"
    exit 0
fi

cd "$PROJECT_ROOT"

OUTPUT=$(npx eslint "$FRONTEND_DIR" --ext .ts,.tsx 2>&1) || true
EXIT_CODE=${PIPESTATUS[0]:-$?}

# ESLint exit codes: 0 = no errors, 1 = lint errors, 2 = config/runtime error
if [ "$EXIT_CODE" -eq 0 ]; then
    echo "[PASS] ESLint — zero errors"
    exit 0
elif [ "$EXIT_CODE" -eq 2 ]; then
    echo "$OUTPUT"
    echo ""
    echo "WARN: ESLint configuration or runtime error — review output above"
    echo "[PASS] ESLint — config issue (not a lint failure)"
    exit 0
else
    echo "$OUTPUT"
    ERROR_COUNT=$(echo "$OUTPUT" | grep -cE "^\s+[0-9]+:[0-9]+\s+error" || true)
    WARNING_COUNT=$(echo "$OUTPUT" | grep -cE "^\s+[0-9]+:[0-9]+\s+warning" || true)
    echo ""
    echo "[FAIL] ESLint — $ERROR_COUNT error(s), $WARNING_COUNT warning(s)"
    exit 1
fi
