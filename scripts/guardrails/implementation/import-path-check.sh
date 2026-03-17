#!/usr/bin/env bash
# Import path validation — ensures no Go files use double-nested module paths
# (e.g., platform/src/services/ when go.mod is in src/)
set -euo pipefail

SRC_DIR="$(dirname "$0")/../../../src"
echo "=== Import Path Check ==="

# Read module path from go.mod
if [[ ! -f "$SRC_DIR/go.mod" ]]; then
    echo "FAIL: go.mod not found at $SRC_DIR/go.mod"
    exit 1
fi

MODULE_PATH=$(grep '^module ' "$SRC_DIR/go.mod" | awk '{print $2}')
if [[ -z "$MODULE_PATH" ]]; then
    echo "FAIL: Could not extract module path from go.mod"
    exit 1
fi

echo "Module path: $MODULE_PATH"

# The module root directory name (e.g., "src" if go.mod is at src/go.mod)
MODULE_ROOT_DIR=$(basename "$(cd "$SRC_DIR" && pwd)")

# Check for double-nested imports: module_path/module_root_dir/
# e.g., github.com/motadata/platform/src/services/ (wrong)
# vs    github.com/motadata/platform/services/ (correct)
BAD_PATTERN="${MODULE_PATH}/${MODULE_ROOT_DIR}/"

echo "Checking for bad import pattern: $BAD_PATTERN"

VIOLATIONS=$(grep -r "$BAD_PATTERN" "$SRC_DIR" --include="*.go" -l 2>/dev/null || true)

if [[ -n "$VIOLATIONS" ]]; then
    echo "FAIL: Found files with incorrect import paths (double-nested module root):"
    echo ""
    while IFS= read -r file; do
        echo "  $file"
        grep -n "$BAD_PATTERN" "$file" | head -5 | sed 's/^/    /'
    done <<< "$VIOLATIONS"
    echo ""
    echo "Fix: Replace '$BAD_PATTERN' with '${MODULE_PATH}/' in all import statements"
    VIOLATION_COUNT=$(echo "$VIOLATIONS" | wc -l)
    echo "Total files affected: $VIOLATION_COUNT"
    exit 1
fi

echo "PASS: All import paths are correctly derived from module root"
exit 0
