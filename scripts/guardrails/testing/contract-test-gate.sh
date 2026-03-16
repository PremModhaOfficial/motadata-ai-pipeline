#!/usr/bin/env bash
set -euo pipefail
echo "=== Contract Test Gate ==="
cd "$(git rev-parse --show-toplevel)/src" 2>/dev/null || cd src 2>/dev/null || { echo "SKIP: src/ directory not found"; exit 0; }
echo "Running contract tests..."
go test -tags=contract -count=1 -timeout=5m ./tests/contracts/... 2>&1
EXIT_CODE=$?
if [ $EXIT_CODE -eq 0 ]; then echo "PASS: Contract tests passed"; else echo "FAIL: Contract tests failed"; fi
exit $EXIT_CODE
