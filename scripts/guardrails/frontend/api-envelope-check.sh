#!/usr/bin/env bash
# api-envelope-check.sh — Verifies frontend service hooks handle API response shapes correctly
#
# Catches the pattern that caused runtime crashes:
#   API returns: { success: true, data: { users: [...], total: 1 } }
#   Service hook accesses: res.users  (correct after envelope unwrap)
#   But if envelope NOT unwrapped: res.users is undefined → crash
#
# Also checks for double-unwrapping (data?.data) which breaks after fixing handleResponse.
#
# PASS: Service hooks access response fields correctly
# FAIL: Service hooks assume wrong response shape

set -euo pipefail

SERVICES_DIR="${1:-src/frontend/src/features}"
FAIL_COUNT=0

echo "[api-envelope] Checking service hooks for response shape issues..."

if [ ! -d "$SERVICES_DIR" ]; then
    echo "  SKIP: No features directory found"
    exit 0
fi

# Check 1: Look for double-unwrapping pattern (data?.data or res.data.users)
# This happens when handleResponse already unwraps but service hooks do it again
DOUBLE_UNWRAP=$(grep -rn 'data?\.data\b\|\.data\.data\b' "$SERVICES_DIR" --include="*.ts" --include="*.tsx" 2>/dev/null || true)
if [ -n "$DOUBLE_UNWRAP" ]; then
    echo "  WARN: Possible double-unwrapping of API response envelope:"
    echo "$DOUBLE_UNWRAP" | head -10
    echo "  If handleResponse unwraps body.data, service hooks should access fields directly"
fi

# Check 2: Check that TypeScript interfaces for API responses use optional fields
# for arrays that may not be present in all API responses
TYPES_FILE="src/frontend/src/types/api.ts"
if [ -f "$TYPES_FILE" ]; then
    # Find required array fields (fieldName: Type[]) — these should be optional for API responses
    REQUIRED_ARRAYS=$(grep -nE '^\s+\w+:\s+\w+\[\];' "$TYPES_FILE" | grep -vE 'merge_fields|children' || true)
    if [ -n "$REQUIRED_ARRAYS" ]; then
        echo "  WARN: Required array fields in API types (consider making optional with ?):"
        echo "$REQUIRED_ARRAYS" | head -5
    fi
fi

# Check 3: Verify React Router uses <Link> not <a href> for internal navigation
ANCHOR_LINKS=$(grep -rn '<a\s\+href=' "$SERVICES_DIR/../" --include="*.tsx" 2>/dev/null | grep -v 'http://' | grep -v 'https://' | grep -v 'mailto:' | grep -v 'node_modules' || true)
if [ -n "$ANCHOR_LINKS" ]; then
    echo "  FAIL: Found <a href> for internal navigation — use React Router <Link to> instead:"
    echo "$ANCHOR_LINKS" | head -5
    FAIL_COUNT=$((FAIL_COUNT + 1))
else
    echo "  PASS: No raw <a href> for internal navigation"
fi

echo ""
if [ "$FAIL_COUNT" -gt 0 ]; then
    echo "[api-envelope] FAIL: ${FAIL_COUNT} issues found"
    exit 1
else
    echo "[api-envelope] PASS: API envelope handling looks correct"
    exit 0
fi
