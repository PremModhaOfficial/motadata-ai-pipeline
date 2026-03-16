#!/usr/bin/env bash
set -euo pipefail
echo "=== Integration Test Gate ==="
cd "$(git rev-parse --show-toplevel)/src" 2>/dev/null || cd src 2>/dev/null || { echo "SKIP: src/ directory not found"; exit 0; }
if ! command -v docker >/dev/null 2>&1; then echo "SKIP: Docker not available for testcontainers"; exit 0; fi
echo "Running integration tests (requires Docker)..."
go test -race -tags=integration -count=1 -timeout=10m ./tests/... 2>&1 || go test -race -tags=integration -count=1 -timeout=10m ./... 2>&1
EXIT_CODE=$?
if [ $EXIT_CODE -eq 0 ]; then echo "PASS: Integration tests passed"; else echo "FAIL: Integration tests failed"; fi
exit $EXIT_CODE
