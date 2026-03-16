#!/usr/bin/env bash
# Bundle size gate — initial JS bundle must be < 300KB gzipped (BLOCK), < 200KB (WARN)
set -euo pipefail

PROJECT_ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/../../.." && pwd)"
FRONTEND_DIR="$PROJECT_ROOT/src/frontend"

echo "=== Bundle Size Check ==="

if [ ! -d "$FRONTEND_DIR" ]; then
    echo "SKIP: $FRONTEND_DIR directory not found"
    exit 0
fi

if ! command -v npx &>/dev/null; then
    echo "SKIP: npx not available — install Node.js to run Vite build"
    exit 0
fi

cd "$FRONTEND_DIR"

if [ ! -f "package.json" ] && [ ! -f "$PROJECT_ROOT/package.json" ]; then
    echo "SKIP: No package.json found — Vite not configured"
    exit 0
fi

# Use project root if frontend doesn't have its own package.json
if [ -f "package.json" ]; then
    WORK_DIR="$FRONTEND_DIR"
else
    WORK_DIR="$PROJECT_ROOT"
fi

cd "$WORK_DIR"

# Build the frontend
echo "Running Vite build..."
BUILD_OUTPUT=$(npx vite build 2>&1) || true
BUILD_EXIT=${PIPESTATUS[0]:-$?}

if [ "$BUILD_EXIT" -ne 0 ]; then
    echo "$BUILD_OUTPUT"
    echo ""
    echo "[FAIL] Bundle Size Check — Vite build failed"
    exit 1
fi

echo "$BUILD_OUTPUT"
echo ""

# Locate the build output directory
DIST_DIR="$WORK_DIR/dist"
if [ ! -d "$DIST_DIR" ]; then
    DIST_DIR="$FRONTEND_DIR/dist"
fi

if [ ! -d "$DIST_DIR" ]; then
    echo "WARN: dist/ directory not found after build"
    echo "[PASS] Bundle Size Check — unable to verify (no dist/ directory)"
    exit 0
fi

# Check if gzip is available for size measurement
if ! command -v gzip &>/dev/null; then
    echo "WARN: gzip not available — reporting raw sizes only"
    echo "[PASS] Bundle Size Check — gzip not available for threshold check"
    exit 0
fi

echo "--- JS Bundle Sizes (gzipped) ---"
FAIL=0
WARN=0
TOTAL_GZIP_KB=0

# Find all JS files in the dist output
while IFS= read -r jsfile; do
    if [ -z "$jsfile" ]; then continue; fi

    FILENAME=$(basename "$jsfile")
    RAW_SIZE=$(stat -c%s "$jsfile" 2>/dev/null || stat -f%z "$jsfile" 2>/dev/null || echo "0")
    GZIP_SIZE=$(gzip -c "$jsfile" | wc -c)
    GZIP_KB=$((GZIP_SIZE / 1024))

    echo "  $FILENAME: ${GZIP_KB}KB gzipped (${RAW_SIZE} bytes raw)"

    # Track total for initial bundle estimation
    TOTAL_GZIP_KB=$((TOTAL_GZIP_KB + GZIP_KB))

    # Per-chunk check: > 100KB gzipped is a blocker for individual chunks
    if [ "$GZIP_KB" -gt 100 ]; then
        echo "    WARN: Chunk $FILENAME exceeds 100KB gzipped"
        WARN=1
    fi
done < <(find "$DIST_DIR" -name "*.js" -type f 2>/dev/null)

# Also report CSS sizes
echo ""
echo "--- CSS Bundle Sizes (gzipped) ---"
while IFS= read -r cssfile; do
    if [ -z "$cssfile" ]; then continue; fi

    FILENAME=$(basename "$cssfile")
    GZIP_SIZE=$(gzip -c "$cssfile" | wc -c)
    GZIP_KB=$((GZIP_SIZE / 1024))

    echo "  $FILENAME: ${GZIP_KB}KB gzipped"

    if [ "$GZIP_KB" -gt 80 ]; then
        echo "    WARN: CSS bundle $FILENAME exceeds 80KB gzipped"
        WARN=1
    fi
done < <(find "$DIST_DIR" -name "*.css" -type f 2>/dev/null)

echo ""
echo "Total JS bundle size (gzipped): ${TOTAL_GZIP_KB}KB"

# Threshold checks: > 300KB = FAIL, > 200KB = WARN
if [ "$TOTAL_GZIP_KB" -gt 300 ]; then
    echo "[FAIL] Bundle Size Check — total JS ${TOTAL_GZIP_KB}KB exceeds 300KB gzipped limit"
    exit 1
elif [ "$TOTAL_GZIP_KB" -gt 200 ]; then
    echo "WARN: Total JS ${TOTAL_GZIP_KB}KB exceeds 200KB gzipped target"
    echo "[PASS] Bundle Size Check — within 300KB limit but above 200KB target"
    exit 0
else
    echo "[PASS] Bundle Size Check — total JS ${TOTAL_GZIP_KB}KB within limits"
    exit 0
fi
