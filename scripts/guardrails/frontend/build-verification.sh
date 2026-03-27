#!/usr/bin/env bash
# build-verification.sh — Verify that vite build produces dist/ successfully
# Part of Wave 4 frontend guardrails

set -euo pipefail

FRONTEND_DIR="${1:-src/frontend}"
RESULT="PASS"
ISSUES=()

echo "=== Frontend Build Verification ==="
echo "Directory: ${FRONTEND_DIR}"

# Check if frontend directory exists
if [ ! -d "$FRONTEND_DIR" ]; then
  echo "SKIP: No frontend directory at ${FRONTEND_DIR}"
  exit 0
fi

# Check if package.json exists
if [ ! -f "${FRONTEND_DIR}/package.json" ]; then
  echo "FAIL: No package.json in ${FRONTEND_DIR}"
  exit 1
fi

# Run vite build
echo "Running vite build..."
cd "$FRONTEND_DIR"

if npx vite build --mode production 2>&1; then
  echo "Build completed."
else
  RESULT="FAIL"
  ISSUES+=("vite build failed — check TypeScript errors and import resolution")
fi

# Verify dist/ was created
if [ ! -d "dist" ]; then
  RESULT="FAIL"
  ISSUES+=("dist/ directory not created after build")
elif [ ! -f "dist/index.html" ]; then
  RESULT="FAIL"
  ISSUES+=("dist/index.html not found — SPA entry point missing")
fi

# Check bundle sizes (WARNING only)
if [ -d "dist/assets" ]; then
  JS_SIZE=$(find dist/assets -name "*.js" -exec cat {} + 2>/dev/null | wc -c)
  CSS_SIZE=$(find dist/assets -name "*.css" -exec cat {} + 2>/dev/null | wc -c)

  JS_KB=$((JS_SIZE / 1024))
  CSS_KB=$((CSS_SIZE / 1024))

  echo "JS bundle size: ${JS_KB}KB (uncompressed)"
  echo "CSS bundle size: ${CSS_KB}KB (uncompressed)"

  # Rough gzip estimate (~30% of original)
  JS_GZIP_EST=$((JS_KB * 30 / 100))
  CSS_GZIP_EST=$((CSS_KB * 30 / 100))

  if [ "$JS_GZIP_EST" -gt 300 ]; then
    RESULT="FAIL"
    ISSUES+=("JS bundle estimated gzipped size ${JS_GZIP_EST}KB exceeds 300KB BLOCKER threshold")
  elif [ "$JS_GZIP_EST" -gt 200 ]; then
    echo "WARNING: JS bundle estimated gzipped size ${JS_GZIP_EST}KB exceeds 200KB WARNING threshold"
  fi

  if [ "$CSS_GZIP_EST" -gt 80 ]; then
    RESULT="FAIL"
    ISSUES+=("CSS bundle estimated gzipped size ${CSS_GZIP_EST}KB exceeds 80KB BLOCKER threshold")
  fi
fi

# Report
echo ""
echo "=== Build Verification Result: ${RESULT} ==="
if [ ${#ISSUES[@]} -gt 0 ]; then
  for issue in "${ISSUES[@]}"; do
    echo "  - ${issue}"
  done
fi

if [ "$RESULT" = "FAIL" ]; then
  exit 1
fi
exit 0
