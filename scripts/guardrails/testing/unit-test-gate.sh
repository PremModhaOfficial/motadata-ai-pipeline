#!/usr/bin/env bash
set -euo pipefail
echo "=== Unit Test Gate ==="
cd "$(git rev-parse --show-toplevel)/src" 2>/dev/null || cd src 2>/dev/null || { echo "SKIP: src/ directory not found"; exit 0; }
echo "Running unit tests with race detector..."
go test -race -count=1 -short ./... 2>&1
EXIT_CODE=$?
if [ $EXIT_CODE -eq 0 ]; then echo "PASS: All unit tests passed"; else echo "FAIL: Unit tests failed"; fi
exit $EXIT_CODE
