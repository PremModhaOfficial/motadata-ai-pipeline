#!/usr/bin/env bash
# License compliance gate — no copyleft/restricted licenses
set -euo pipefail
cd "$(dirname "$0")/../../../src"
echo "=== License Check ==="
if ! command -v go-licenses &>/dev/null; then
    echo "WARN: go-licenses not installed — skipping"
    exit 0
fi
if go-licenses check ./... 2>/dev/null; then
    echo "PASS: All dependency licenses are acceptable"
    exit 0
else
    echo "FAIL: License compliance violations found"
    exit 1
fi
