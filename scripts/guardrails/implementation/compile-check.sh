#!/usr/bin/env bash
# Compilation gate — go build must succeed
set -euo pipefail
cd "$(dirname "$0")/../../../src"
echo "=== Compilation Check ==="
if go build ./...; then
    echo "PASS: All packages compile"
    exit 0
else
    echo "FAIL: Compilation errors found"
    exit 1
fi
