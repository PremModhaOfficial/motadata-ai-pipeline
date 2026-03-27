#!/usr/bin/env bash
# frontend-api-alignment-check.sh — Verifies frontend API calls align with backend routes
#
# Extracts all API paths from frontend service files and compares against
# the backend route table in src/gateway/internal/adapters/http/routes.go.
#
# Checks:
#   1. Every frontend API path has a matching backend route
#   2. HTTP methods match (GET/POST/PUT/PATCH/DELETE)
#   3. Path structure matches (no invented prefixes like /incident-config/)
#
# PASS: All frontend API calls match backend routes
# FAIL: One or more mismatches found

set -euo pipefail

PROJECT_ROOT="${1:-.}"
FRONTEND_DIR="$PROJECT_ROOT/src/frontend"
ROUTES_FILE="$PROJECT_ROOT/src/gateway/internal/adapters/http/routes.go"

FAIL_COUNT=0
WARN_COUNT=0
CHECKED=0

echo "[frontend-api-alignment] Checking frontend API paths against backend routes..."

if [ ! -d "$FRONTEND_DIR" ]; then
    echo "  SKIP: No frontend directory found at $FRONTEND_DIR"
    exit 0
fi

if [ ! -f "$ROUTES_FILE" ]; then
    echo "  SKIP: No routes.go found at $ROUTES_FILE"
    exit 0
fi

# Step 1: Extract all backend routes (method + path)
BACKEND_ROUTES=$(grep -E 'Method:|Path:' "$ROUTES_FILE" | paste - - | \
    sed 's/.*Method: "\([A-Z]*\)".*Path: "\([^"]*\)".*/\1 \2/' | sort -u)

echo "  Found $(echo "$BACKEND_ROUTES" | wc -l) backend routes"

# Step 2: Extract frontend API calls
# Pattern: apiClient.get/post/put/patch/delete('path' or `path`)
FRONTEND_CALLS=$(grep -rn "apiClient\.\(get\|post\|put\|patch\|delete\)" "$FRONTEND_DIR" \
    --include="*.ts" --include="*.tsx" 2>/dev/null | \
    grep -v "node_modules" | grep -v ".test." || true)

if [ -z "$FRONTEND_CALLS" ]; then
    echo "  SKIP: No frontend API calls found"
    exit 0
fi

echo "  Scanning frontend API calls..."

# Step 3: Parse and check each frontend call
while IFS= read -r line; do
    [ -z "$line" ] && continue
    FILE=$(echo "$line" | cut -d: -f1)
    LINENO_VAL=$(echo "$line" | cut -d: -f2)
    CONTENT=$(echo "$line" | cut -d: -f3-)

    # Extract method
    METHOD=""
    case "$CONTENT" in
        *apiClient.get*) METHOD="GET" ;;
        *apiClient.post*) METHOD="POST" ;;
        *apiClient.put*) METHOD="PUT" ;;
        *apiClient.patch*) METHOD="PATCH" ;;
        *apiClient.delete*) METHOD="DELETE" ;;
    esac
    [ -z "$METHOD" ] && continue

    # Extract path — handle both single quotes and template literals
    PATH_VAL=$(echo "$CONTENT" | grep -oE "'[^']+'" | head -1 | tr -d "'" || true)
    if [ -z "$PATH_VAL" ]; then
        # Template literal: extract static prefix
        PATH_VAL=$(echo "$CONTENT" | grep -oE '`[^`]+`' | head -1 | tr -d '`' | sed 's/\$\{[^}]*\}/{id}/g' || true)
    fi
    [ -z "$PATH_VAL" ] && continue

    CHECKED=$((CHECKED + 1))

    # Normalize: strip /api prefix if present (reverse proxy may handle this)
    NORMALIZED_PATH=$(echo "$PATH_VAL" | sed 's|^/api||')
    # Convert template params to route.go style: ${incidentId} → {incidentId}
    NORMALIZED_PATH=$(echo "$NORMALIZED_PATH" | sed 's/\${[^}]*}/{id}/g')
    # Generalize dynamic segments for matching
    MATCH_PATH=$(echo "$NORMALIZED_PATH" | sed 's/[{][^}]*[}]/{id}/g')

    # Check if this path+method exists in backend routes
    # Must check ALL matching paths (e.g., /v1/roles has both GET and POST)
    FOUND=false
    PATH_EXISTS=false
    while IFS= read -r route; do
        [ -z "$route" ] && continue
        ROUTE_METHOD=$(echo "$route" | awk '{print $1}')
        ROUTE_PATH=$(echo "$route" | awk '{print $2}')
        ROUTE_MATCH=$(echo "$ROUTE_PATH" | sed 's/[{][^}]*[}]/{id}/g')

        if [ "$MATCH_PATH" = "$ROUTE_MATCH" ]; then
            PATH_EXISTS=true
            if [ "$METHOD" = "$ROUTE_METHOD" ]; then
                FOUND=true
                break
            fi
        fi
    done <<< "$BACKEND_ROUTES"

    if [ "$FOUND" = false ] && [ "$PATH_EXISTS" = true ]; then
        echo "  METHOD MISMATCH: $FILE:$LINENO_VAL"
        echo "    Frontend: $METHOD $PATH_VAL"
        echo "    Backend has path but not with method $METHOD"
        FAIL_COUNT=$((FAIL_COUNT + 1))
    fi

    if [ "$FOUND" = false ]; then
        echo "  PATH NOT FOUND: $FILE:$LINENO_VAL"
        echo "    Frontend: $METHOD $PATH_VAL"
        echo "    Normalized: $METHOD $NORMALIZED_PATH"
        FAIL_COUNT=$((FAIL_COUNT + 1))
    fi

done <<< "$FRONTEND_CALLS"

echo ""
echo "  Checked: $CHECKED frontend API calls"
echo "  Failures: $FAIL_COUNT"

if [ "$FAIL_COUNT" -gt 0 ]; then
    echo ""
    echo "[frontend-api-alignment] FAIL: $FAIL_COUNT API mismatches between frontend and backend"
    echo "  Fix: Update frontend service files to match routes defined in routes.go"
    exit 1
else
    echo ""
    echo "[frontend-api-alignment] PASS: All frontend API calls align with backend routes"
    exit 0
fi
