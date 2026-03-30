#!/usr/bin/env bash
# api-contract-alignment-check.sh — Verifies frontend API client unwraps backend response envelope
#
# Backend returns: { success: true, data: <payload> }
# Frontend MUST unwrap this envelope in handleResponse so service hooks get <payload> directly.
#
# Also checks that error responses use body.error.code/message (not body.code/message).
#
# PASS: api-client.ts correctly unwraps the envelope
# FAIL: api-client.ts returns raw body without unwrapping

set -euo pipefail

API_CLIENT="${1:-src/frontend/services/api-client.ts}"
FAIL_COUNT=0

echo "[api-contract-alignment] Checking ${API_CLIENT}..."

if [ ! -f "$API_CLIENT" ]; then
    echo "  FAIL: api-client.ts not found at ${API_CLIENT}"
    exit 1
fi

# Check 1: handleResponse must unwrap body.data
if grep -q 'body\.data' "$API_CLIENT"; then
    echo "  PASS: handleResponse unwraps body.data"
else
    echo "  FAIL: handleResponse does NOT unwrap body.data — backend returns {success, data} envelope"
    echo "        Add: if (body?.success && body?.data !== undefined) return body.data as T;"
    FAIL_COUNT=$((FAIL_COUNT + 1))
fi

# Check 2: Error handling should use body.error (not body.code directly)
if grep -q 'body\.error\|body?\.\error' "$API_CLIENT"; then
    echo "  PASS: Error handling uses body.error"
else
    if grep -q 'body?\.\(code\|message\)' "$API_CLIENT"; then
        echo "  WARN: Error handling uses body.code/message directly — backend wraps errors in body.error.{code,message}"
        FAIL_COUNT=$((FAIL_COUNT + 1))
    else
        echo "  PASS: Error handling pattern acceptable"
    fi
fi

# Check 3: No hardcoded API URLs (localhost, IPs)
HARDCODED=$(grep -nE 'localhost:[0-9]+|172\.[0-9]+\.[0-9]+\.[0-9]+|http://[0-9]+\.' "$API_CLIENT" || true)
if [ -n "$HARDCODED" ]; then
    echo "  FAIL: Hardcoded API URL found:"
    echo "  ${HARDCODED}"
    echo "  Fix: Use import.meta.env.VITE_API_URL or relative paths"
    FAIL_COUNT=$((FAIL_COUNT + 1))
else
    echo "  PASS: No hardcoded API URLs"
fi

# Check 4: Auth token from memory store (not localStorage)
if grep -q 'localStorage\|sessionStorage' "$API_CLIENT"; then
    echo "  FAIL: Auth token stored in localStorage/sessionStorage — use in-memory store only"
    FAIL_COUNT=$((FAIL_COUNT + 1))
else
    echo "  PASS: No localStorage/sessionStorage usage"
fi

# Check 5: No /api/v1/ prefix in service files (should be /v1/ — nginx proxies /v1/* to API Gateway)
FRONTEND_DIR="${2:-src/frontend}"
if [ -d "$FRONTEND_DIR" ]; then
    API_PREFIX_ISSUES=$(grep -rn "'/api/v1\|\"\/api\/v1\|/api/v1/" "$FRONTEND_DIR" --include="*.ts" --include="*.tsx" 2>/dev/null | grep -v node_modules | grep -v "\.test\." || true)
    if [ -n "$API_PREFIX_ISSUES" ]; then
        echo "  FAIL: Frontend uses /api/v1/ prefix but backend routes use /v1/ (no /api prefix)"
        echo "  Files with wrong prefix:"
        echo "$API_PREFIX_ISSUES" | head -10
        echo "  Fix: Remove /api prefix — nginx and Vite dev proxy forward /v1/* to API Gateway"
        FAIL_COUNT=$((FAIL_COUNT + 1))
    else
        echo "  PASS: No /api/v1/ prefix found — using correct /v1/ paths"
    fi

    # Check 6: HTTP method alignment — flag PUT where PATCH expected (common mismatch)
    PUT_CALLS=$(grep -rn "\.put\b\|apiClient\.put" "$FRONTEND_DIR" --include="*.ts" --include="*.tsx" 2>/dev/null | grep -v node_modules | grep -v "\.test\." || true)
    if [ -n "$PUT_CALLS" ]; then
        echo "  WARN: Found PUT calls — backend typically uses PATCH for updates. Verify against routes.go:"
        echo "$PUT_CALLS" | head -5
    else
        echo "  PASS: No PUT calls found (backend uses PATCH for updates)"
    fi
fi

echo ""
if [ "$FAIL_COUNT" -gt 0 ]; then
    echo "[api-contract-alignment] FAIL: ${FAIL_COUNT} contract alignment issues found"
    exit 1
else
    echo "[api-contract-alignment] PASS: API client correctly aligned with backend contracts"
    exit 0
fi
