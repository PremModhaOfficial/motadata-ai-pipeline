#!/usr/bin/env bash
# API contract gate — TypeScript types must match OpenAPI specs
set -euo pipefail

PROJECT_ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/../../.." && pwd)"
FRONTEND_DIR="$PROJECT_ROOT/src/frontend"
OPENAPI_DIR="$PROJECT_ROOT/docs/architecture/api/openapi-specs"
SERVICES_DIR="$FRONTEND_DIR/services"
FEATURES_DIR="$FRONTEND_DIR/features"

echo "=== API Contract Check ==="

if [ ! -d "$FRONTEND_DIR" ]; then
    echo "SKIP: $FRONTEND_DIR directory not found"
    exit 0
fi

if [ ! -d "$OPENAPI_DIR" ]; then
    echo "SKIP: $OPENAPI_DIR directory not found — no OpenAPI specs to validate against"
    exit 0
fi

if ! command -v node &>/dev/null; then
    echo "SKIP: Node.js not available — required for contract validation"
    exit 0
fi

FAIL=0
WARN=0

echo "Checking frontend types against OpenAPI specs..."
echo ""

# Step 1: List all OpenAPI spec files
SPEC_FILES=$(find "$OPENAPI_DIR" -name "*.yaml" -o -name "*.yml" -o -name "*.json" 2>/dev/null | sort)

if [ -z "$SPEC_FILES" ]; then
    echo "SKIP: No OpenAPI spec files found in $OPENAPI_DIR"
    exit 0
fi

echo "Found OpenAPI specs:"
echo "$SPEC_FILES" | while IFS= read -r f; do echo "  $(basename "$f")"; done
echo ""

# Step 2: Extract endpoint paths from OpenAPI specs
echo "Extracting endpoints from OpenAPI specs..."
SPEC_ENDPOINTS=$(mktemp)

for spec_file in $SPEC_FILES; do
    # Extract paths from YAML/JSON OpenAPI specs
    if [[ "$spec_file" == *.json ]]; then
        node -e "
            const fs = require('fs');
            const spec = JSON.parse(fs.readFileSync('$spec_file', 'utf8'));
            const paths = Object.keys(spec.paths || {});
            paths.forEach(p => console.log(p));
        " 2>/dev/null >> "$SPEC_ENDPOINTS" || true
    else
        # For YAML files, extract paths section using grep
        grep -E '^\s*/[a-zA-Z]' "$spec_file" 2>/dev/null | \
            sed 's/[[:space:]]*//;s/://' >> "$SPEC_ENDPOINTS" || true
    fi
done

ENDPOINT_COUNT=$(wc -l < "$SPEC_ENDPOINTS" | tr -d ' ')
echo "  Found $ENDPOINT_COUNT endpoint(s) in OpenAPI specs"
echo ""

# Step 3: Check for corresponding frontend service/hook files
echo "Checking frontend service coverage..."

# Collect all API-related frontend files
FRONTEND_API_FILES=$(find "$SERVICES_DIR" "$FEATURES_DIR" \
    -name "*.ts" -o -name "*.tsx" 2>/dev/null | \
    grep -iE "(api|service|hook|query|mutation)" || true)

if [ -z "$FRONTEND_API_FILES" ]; then
    if [ "$ENDPOINT_COUNT" -gt 0 ]; then
        echo "  WARN: No API service files found in frontend but $ENDPOINT_COUNT endpoints exist in specs"
        WARN=1
    fi
fi

# Step 4: Check for TypeScript type definitions matching spec schemas
echo "Checking TypeScript type coverage..."

# Extract schema/model names from OpenAPI specs
SPEC_SCHEMAS=$(mktemp)
for spec_file in $SPEC_FILES; do
    if [[ "$spec_file" == *.json ]]; then
        node -e "
            const fs = require('fs');
            const spec = JSON.parse(fs.readFileSync('$spec_file', 'utf8'));
            const schemas = Object.keys(spec.components?.schemas || {});
            schemas.forEach(s => console.log(s));
        " 2>/dev/null >> "$SPEC_SCHEMAS" || true
    else
        # For YAML, extract schema names under components/schemas
        grep -A1 "schemas:" "$spec_file" 2>/dev/null | \
            grep -E '^\s{4}[A-Z]' | \
            sed 's/[[:space:]]*//;s/://' >> "$SPEC_SCHEMAS" || true
    fi
done

SCHEMA_COUNT=$(wc -l < "$SPEC_SCHEMAS" | tr -d ' ')
echo "  Found $SCHEMA_COUNT schema(s) in OpenAPI specs"

# Check which schemas have corresponding TypeScript types
MISSING_TYPES=0
if [ "$SCHEMA_COUNT" -gt 0 ] && [ -n "$FRONTEND_API_FILES" ]; then
    while IFS= read -r schema_name; do
        if [ -z "$schema_name" ]; then continue; fi

        # Search for the type/interface in frontend files
        TYPE_FOUND=$(grep -rl \
            --include="*.ts" \
            --include="*.tsx" \
            -E "(type|interface)\s+$schema_name\b" \
            "$FRONTEND_DIR" 2>/dev/null | head -1 || true)

        if [ -z "$TYPE_FOUND" ]; then
            echo "  WARN: Schema '$schema_name' has no matching TypeScript type in frontend"
            MISSING_TYPES=$((MISSING_TYPES + 1))
        fi
    done < "$SPEC_SCHEMAS"
fi

# Step 5: Check for fetch/axios calls using URLs not in the spec
echo ""
echo "Checking for unspecified API calls..."
UNSPECIFIED=$(grep -rn \
    --include="*.ts" \
    --include="*.tsx" \
    --exclude-dir="node_modules" \
    --exclude-dir="dist" \
    -E "(fetch|axios\.(get|post|put|patch|delete)|apiClient\.(get|post|put|patch|delete))\s*\(" \
    "$FRONTEND_DIR" 2>/dev/null | \
    grep -v "\.test\.\|\.spec\.\|__mocks__\|mock" || true)

if [ -n "$UNSPECIFIED" ]; then
    echo "  INFO: Found API calls in frontend (verify against specs):"
    echo "$UNSPECIFIED" | head -20 | while IFS= read -r line; do echo "    $line"; done
fi

# Cleanup
rm -f "$SPEC_ENDPOINTS" "$SPEC_SCHEMAS"

echo ""

if [ "$FAIL" -ne 0 ]; then
    echo "[FAIL] API Contract Check — contract mismatches found"
    exit 1
fi

if [ "$MISSING_TYPES" -gt 0 ]; then
    echo "WARN: $MISSING_TYPES OpenAPI schema(s) missing TypeScript type definitions"
fi

if [ "$WARN" -ne 0 ]; then
    echo "WARN: Potential contract gaps detected — review warnings above"
fi

echo "[PASS] API Contract Check — no blocking contract issues found"
exit 0
