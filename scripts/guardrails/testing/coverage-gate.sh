#!/usr/bin/env bash
set -euo pipefail
echo "=== Coverage Gate ==="
REPORT_DIR="docs/testing/test-results/coverage"
mkdir -p "$REPORT_DIR"
cd "$(git rev-parse --show-toplevel)/src" 2>/dev/null || cd src 2>/dev/null || { echo "SKIP: src/ directory not found"; exit 0; }
FAIL=0
WARN=0
echo "Checking coverage per package..."
for pkg in $(go list ./... 2>/dev/null | grep -v /tests/ | grep -v /mocks/); do
  COV=$(go test -coverprofile=/tmp/cov.out -short "$pkg" 2>/dev/null | grep -oP 'coverage: \K[0-9.]+' || echo "0")
  if command -v bc >/dev/null 2>&1; then
    if [ "$(echo "$COV < 70" | bc -l)" -eq 1 ]; then
      echo "FAIL: $pkg coverage ${COV}% (minimum 70%)"
      FAIL=1
    elif [ "$(echo "$COV < 85" | bc -l)" -eq 1 ]; then
      echo "WARN: $pkg coverage ${COV}% (target 85%)"
      WARN=1
    else
      echo "PASS: $pkg coverage ${COV}%"
    fi
  else
    echo "INFO: $pkg coverage ${COV}% (bc not available for threshold check)"
  fi
done
if [ $FAIL -eq 1 ]; then echo "FAIL: Coverage gate failed — packages below 70%"; exit 1; fi
if [ $WARN -eq 1 ]; then echo "WARN: Some packages below 85% target"; fi
echo "PASS: Coverage gate passed"
exit 0
