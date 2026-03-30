#!/bin/bash
# time-sleep-ban.sh — Ban time.Sleep in test files
# Created by learning-engine run f6199858 based on TS-002 (flaky NATS assertion tests)
# Recurring pattern from runs 5+6: agents use time.Sleep for async assertions

set -euo pipefail

SRC_DIR="${1:-src}"
EXIT_CODE=0

count=$(grep -rn 'time\.Sleep' "$SRC_DIR"/ --include="*_test.go" 2>/dev/null | wc -l)

if [ "$count" -gt 0 ]; then
  echo "FAIL: $count time.Sleep occurrences in test files"
  echo "---"
  grep -rn 'time\.Sleep' "$SRC_DIR"/ --include="*_test.go" 2>/dev/null
  echo "---"
  echo "Use require.Eventually(t, func() bool { ... }, timeout, interval) for async assertions."
  echo "time.Sleep causes flaky tests that intermittently fail in CI."
  EXIT_CODE=1
fi

if [ "$EXIT_CODE" -eq 0 ]; then
  echo "PASS: No time.Sleep in test files"
fi

exit $EXIT_CODE
