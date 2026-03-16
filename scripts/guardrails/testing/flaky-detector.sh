#!/usr/bin/env bash
set -euo pipefail
echo "=== Flaky Test Detector ==="
cd "$(git rev-parse --show-toplevel)/src" 2>/dev/null || cd src 2>/dev/null || { echo "SKIP: src/ directory not found"; exit 0; }
REPORT="../docs/testing/test-results/flaky-tests.md"
mkdir -p "$(dirname "$REPORT")"
echo "# Flaky Test Report" > "$REPORT"
echo "" >> "$REPORT"
echo "Running tests 3 times to detect flaky tests..."
PASS_COUNT=0
FAIL_COUNT=0
for i in 1 2 3; do
  echo "Run $i/3..."
  if go test -short -count=1 ./... >/dev/null 2>&1; then
    PASS_COUNT=$((PASS_COUNT + 1))
  else
    FAIL_COUNT=$((FAIL_COUNT + 1))
  fi
done
if [ $FAIL_COUNT -eq 0 ]; then
  echo "PASS: All 3 runs passed — no flaky tests detected"
  echo "No flaky tests detected (3/3 runs passed)" >> "$REPORT"
elif [ $PASS_COUNT -eq 0 ]; then
  echo "FAIL: All 3 runs failed — consistent failure (not flaky, but broken)"
  echo "All runs failed — consistent test failures" >> "$REPORT"
  exit 1
else
  echo "WARN: Inconsistent results ($PASS_COUNT pass, $FAIL_COUNT fail) — flaky tests detected"
  echo "**FLAKY TESTS DETECTED**: $PASS_COUNT/3 runs passed, $FAIL_COUNT/3 failed" >> "$REPORT"
  echo "" >> "$REPORT"
  echo "Run \`go test -v -count=1 ./...\` to identify specific flaky tests." >> "$REPORT"
fi
exit 0
