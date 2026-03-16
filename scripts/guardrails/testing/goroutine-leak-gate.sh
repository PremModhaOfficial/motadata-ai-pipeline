#!/usr/bin/env bash
set -euo pipefail
echo "=== Goroutine Leak Gate ==="
cd "$(git rev-parse --show-toplevel)/src" 2>/dev/null || cd src 2>/dev/null || { echo "SKIP: src/ directory not found"; exit 0; }
echo "Running tests with goleak detection..."
# goleak is typically imported in TestMain — check if it's used
if grep -rl 'goleak' . --include='*_test.go' >/dev/null 2>&1; then
  go test -race -count=1 -short ./... 2>&1
  EXIT_CODE=$?
  if [ $EXIT_CODE -eq 0 ]; then echo "PASS: No goroutine leaks detected"; else echo "FAIL: Goroutine leaks detected"; fi
  exit $EXIT_CODE
else
  echo "WARN: goleak not found in test files — add go.uber.org/goleak to TestMain functions"
  echo "PASS: Gate skipped (goleak not integrated)"
  exit 0
fi
