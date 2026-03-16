#!/usr/bin/env bash
# Test gate — go test with race detector must pass
set -euo pipefail
cd "$(dirname "$0")/../../../src"
echo "=== Test Check ==="
if go test -race -count=1 ./...; then
    echo "PASS: All tests pass"
    exit 0
else
    echo "FAIL: Test failures found"
    exit 1
fi
