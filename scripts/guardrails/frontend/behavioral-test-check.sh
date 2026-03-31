#!/usr/bin/env bash
# behavioral-test-check.sh — Verifies frontend tests contain behavioral assertions, not just render checks
#
# A test file with ONLY render assertions (toBeInTheDocument, getByText) and ZERO
# interaction tests (userEvent, fireEvent, waitFor+toHaveBeenCalledWith) is testing
# scaffolds, not behavior. Stubs pass render tests. Real implementations pass behavioral tests.
#
# PASS: Every test file has at least one interaction or behavioral assertion
# FAIL: Any test file has zero interactions and only render checks

set -euo pipefail

FRONTEND_DIR="${1:-src/frontend}"
RESULT="PASS"
FAIL_COUNT=0
TOTAL_FILES=0

echo "=== Behavioral Test Check ==="
echo "Directory: ${FRONTEND_DIR}"

if [ ! -d "$FRONTEND_DIR" ]; then
  echo "SKIP: No frontend directory at ${FRONTEND_DIR}"
  exit 0
fi

# Find all test files
TEST_FILES=$(find "$FRONTEND_DIR" -name "*.test.tsx" -o -name "*.test.ts" | grep -v node_modules || true)

if [ -z "$TEST_FILES" ]; then
  echo "SKIP: No test files found"
  exit 0
fi

while IFS= read -r test_file; do
  TOTAL_FILES=$((TOTAL_FILES + 1))

  # Check for interaction indicators
  HAS_USER_EVENT=$(grep -c "userEvent\|user\.click\|user\.type\|user\.selectOptions\|user\.tab\|user\.clear\|user\.keyboard" "$test_file" 2>/dev/null || echo "0")
  HAS_FIRE_EVENT=$(grep -c "fireEvent\." "$test_file" 2>/dev/null || echo "0")
  HAS_BEHAVIORAL_ASSERT=$(grep -c "toHaveBeenCalledWith\|toHaveBeenCalled()\|toHaveBeenCalledTimes\|mockNavigate\|mockMutate\|mockCreate\|mockUpdate\|mockDelete\|\.mutate\b" "$test_file" 2>/dev/null || echo "0")
  HAS_WAIT_FOR=$(grep -c "waitFor\|findBy" "$test_file" 2>/dev/null || echo "0")

  INTERACTION_COUNT=$((HAS_USER_EVENT + HAS_FIRE_EVENT))
  BEHAVIOR_COUNT=$((HAS_BEHAVIORAL_ASSERT + HAS_WAIT_FOR))

  if [ "$INTERACTION_COUNT" -eq 0 ] && [ "$BEHAVIOR_COUNT" -eq 0 ]; then
    # Check if it's ONLY render tests
    HAS_RENDER=$(grep -c "toBeInTheDocument\|getByText\|getByRole\|getByTestId\|render(" "$test_file" 2>/dev/null || echo "0")

    if [ "$HAS_RENDER" -gt 0 ]; then
      echo "  FAIL: $test_file — has render checks ($HAS_RENDER) but ZERO interactions and ZERO behavioral assertions"
      echo "        Add: userEvent.type/click + expect(mock).toHaveBeenCalledWith(...)"
      FAIL_COUNT=$((FAIL_COUNT + 1))
    fi
  fi
done <<< "$TEST_FILES"

# Summary
echo ""
echo "=== Results ==="
echo "Total test files: $TOTAL_FILES"
echo "Files with only render tests: $FAIL_COUNT"

if [ "$FAIL_COUNT" -gt 0 ]; then
  RESULT="FAIL"
  echo ""
  echo "FAIL: $FAIL_COUNT test file(s) contain only render assertions (toBeInTheDocument)"
  echo "      without any user interactions (userEvent) or behavioral assertions (toHaveBeenCalledWith)."
  echo "      These tests pass with stub pages — they don't verify real behavior."
  echo "      Fix: Add interaction tests per /frontend-page-assembly skill Step 6."
  exit 1
fi

echo "PASS: All test files contain behavioral assertions"
exit 0
