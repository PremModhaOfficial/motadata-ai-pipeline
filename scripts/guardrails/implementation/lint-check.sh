#!/usr/bin/env bash
# Lint gate — golangci-lint must pass with zero errors
set -euo pipefail
cd "$(dirname "$0")/../../../src"
echo "=== Lint Check ==="
if ! command -v golangci-lint &>/dev/null; then
    echo "WARN: golangci-lint not installed — skipping"
    exit 0
fi
if golangci-lint run ./...; then
    echo "PASS: No lint errors"
    exit 0
else
    echo "FAIL: Lint errors found"
    exit 1
fi
