#!/usr/bin/env bash
# go.sum existence check — ensures dependency lock file exists
set -euo pipefail

SRC_DIR="$(dirname "$0")/../../../src"
echo "=== go.sum Check ==="

if [[ ! -f "$SRC_DIR/go.mod" ]]; then
    echo "FAIL: go.mod not found at $SRC_DIR/go.mod"
    exit 1
fi

if [[ -f "$SRC_DIR/go.sum" ]]; then
    LINES=$(wc -l < "$SRC_DIR/go.sum")
    echo "PASS: go.sum exists ($LINES entries)"
    exit 0
fi

# go.sum missing — try to generate it
echo "WARN: go.sum not found, attempting go mod tidy..."
if command -v go &>/dev/null; then
    cd "$SRC_DIR"
    if go mod tidy -e 2>/dev/null; then
        if [[ -f "go.sum" ]]; then
            echo "PASS: go.sum generated via go mod tidy"
            exit 0
        fi
    fi
    echo "FAIL: go.sum could not be generated — go mod tidy failed"
    exit 1
fi

echo "FAIL: go.sum missing and Go toolchain not available to generate it"
echo "Fix: Run 'cd src && go mod tidy' to generate go.sum, then commit it"
exit 1
