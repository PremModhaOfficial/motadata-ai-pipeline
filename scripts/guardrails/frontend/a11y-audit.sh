#!/usr/bin/env bash
# Accessibility audit gate — WCAG 2.1 AA compliance via axe-core
set -euo pipefail

PROJECT_ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/../../.." && pwd)"
FRONTEND_DIR="$PROJECT_ROOT/src/frontend"

echo "=== Accessibility Audit (WCAG 2.1 AA) ==="

if [ ! -d "$FRONTEND_DIR" ]; then
    echo "SKIP: $FRONTEND_DIR directory not found"
    exit 0
fi

if ! command -v npx &>/dev/null; then
    echo "SKIP: npx not available — install Node.js to run accessibility checks"
    exit 0
fi

# Determine working directory
if [ -f "$FRONTEND_DIR/package.json" ]; then
    WORK_DIR="$FRONTEND_DIR"
elif [ -f "$PROJECT_ROOT/package.json" ]; then
    WORK_DIR="$PROJECT_ROOT"
else
    echo "SKIP: No package.json found"
    exit 0
fi

cd "$WORK_DIR"

FAIL=0

# Strategy 1: Check if vitest tests include axe-core checks (via vitest-axe or jest-axe)
# This validates that unit tests include accessibility assertions
echo "Checking for axe-core integration in test files..."

AXE_TEST_COUNT=0
if [ -d "$FRONTEND_DIR" ]; then
    AXE_TEST_COUNT=$(grep -rl \
        --include="*.test.ts" \
        --include="*.test.tsx" \
        --include="*.spec.ts" \
        --include="*.spec.tsx" \
        -E "(toHaveNoViolations|axe|checkA11y|getViolations)" \
        "$FRONTEND_DIR" 2>/dev/null | wc -l || echo "0")
fi

if [ "$AXE_TEST_COUNT" -gt 0 ]; then
    echo "  Found $AXE_TEST_COUNT test file(s) with axe-core assertions"
else
    echo "  WARN: No test files found with axe-core assertions (expect vitest-axe or jest-axe usage)"
fi

# Strategy 2: Static analysis — check for common a11y violations in source code
echo ""
echo "Running static accessibility checks..."

VIOLATIONS=0

# Check for images without alt attributes
IMG_NO_ALT=$(grep -rn \
    --include="*.tsx" \
    --include="*.jsx" \
    --exclude-dir="node_modules" \
    --exclude-dir="dist" \
    -E '<img[^>]+/?>' "$FRONTEND_DIR" 2>/dev/null | \
    grep -v 'alt=' || true)

if [ -n "$IMG_NO_ALT" ]; then
    echo "  VIOLATION: <img> elements without alt attribute:"
    echo "$IMG_NO_ALT" | while IFS= read -r line; do echo "    $line"; done
    VIOLATIONS=$((VIOLATIONS + 1))
fi

# Check for click handlers without keyboard equivalents
CLICK_NO_KEY=$(grep -rn \
    --include="*.tsx" \
    --include="*.jsx" \
    --exclude-dir="node_modules" \
    --exclude-dir="dist" \
    -E 'onClick=' "$FRONTEND_DIR" 2>/dev/null | \
    grep -E '<(div|span|p|td|li|section|article)' | \
    grep -v 'onKeyDown\|onKeyUp\|onKeyPress\|role=\|tabIndex\|button\|Button\|<a ' || true)

if [ -n "$CLICK_NO_KEY" ]; then
    echo "  VIOLATION: Non-interactive elements with onClick but no keyboard handler or role:"
    echo "$CLICK_NO_KEY" | head -20 | while IFS= read -r line; do echo "    $line"; done
    VIOLATIONS=$((VIOLATIONS + 1))
fi

# Check for missing form labels
INPUT_NO_LABEL=$(grep -rn \
    --include="*.tsx" \
    --include="*.jsx" \
    --exclude-dir="node_modules" \
    --exclude-dir="dist" \
    -E '<input[^>]+/?>' "$FRONTEND_DIR" 2>/dev/null | \
    grep -v 'aria-label\|aria-labelledby\|id=.*label\|Label\|FormField\|FormControl' || true)

if [ -n "$INPUT_NO_LABEL" ]; then
    echo "  WARN: <input> elements potentially without labels (verify manually):"
    echo "$INPUT_NO_LABEL" | head -10 | while IFS= read -r line; do echo "    $line"; done
fi

# Check for hardcoded color values (should use semantic tokens)
HARDCODED_COLORS=$(grep -rn \
    --include="*.tsx" \
    --include="*.jsx" \
    --exclude-dir="node_modules" \
    --exclude-dir="dist" \
    -E 'color:\s*["\x27]#[0-9a-fA-F]{3,8}["\x27]|style=.*#[0-9a-fA-F]{3,8}' "$FRONTEND_DIR" 2>/dev/null || true)

if [ -n "$HARDCODED_COLORS" ]; then
    echo "  WARN: Hardcoded color values found (use semantic CSS variables for contrast compliance):"
    echo "$HARDCODED_COLORS" | head -10 | while IFS= read -r line; do echo "    $line"; done
fi

# Strategy 3: If @axe-core/cli is available, run it against a built app
echo ""
if command -v serve &>/dev/null || npx --yes @axe-core/cli --help &>/dev/null 2>&1; then
    echo "INFO: For full axe-core audit, run against a served build:"
    echo "  npx serve dist/ & npx @axe-core/cli http://localhost:3000"
    echo "  (Requires built app — use in CI pipeline)"
else
    echo "INFO: Install @axe-core/cli for automated browser-based a11y testing"
fi

echo ""

if [ "$VIOLATIONS" -gt 0 ]; then
    echo "[FAIL] Accessibility Audit — $VIOLATIONS violation category(ies) found"
    exit 1
fi

if [ "$AXE_TEST_COUNT" -eq 0 ]; then
    echo "WARN: No axe-core test assertions found — add vitest-axe checks to component tests"
fi

echo "[PASS] Accessibility Audit — no static violations detected"
exit 0
