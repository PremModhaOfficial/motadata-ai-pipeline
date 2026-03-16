#!/usr/bin/env bash
set -euo pipefail
echo "=== Traceability Gate ==="
MATRIX="docs/testing/test-plan/traceability-matrix.md"
if [ ! -f "$MATRIX" ]; then echo "SKIP: Traceability matrix not found at $MATRIX"; exit 0; fi
echo "Checking requirement-to-test traceability..."
# Extract requirement IDs from matrix (e.g., US-01.1.01, FE-FND-01.1, REQ-001)
REQ_IDS=$(grep -oP '(US-[0-9.]+|FE-FND-[0-9.]+|REQ-[0-9]+|C[0-9]+)' "$MATRIX" 2>/dev/null | sort -u)
if [ -z "$REQ_IDS" ]; then echo "WARN: No requirement IDs found in traceability matrix"; exit 0; fi
TOTAL=$(echo "$REQ_IDS" | wc -l)
MAPPED=0
UNMAPPED=""
for req in $REQ_IDS; do
  # Check if any test file references this requirement
  if grep -rl "$req" src/ --include='*_test.go' >/dev/null 2>&1 || grep -rl "$req" docs/testing/test-cases/ >/dev/null 2>&1; then
    MAPPED=$((MAPPED + 1))
  else
    UNMAPPED="$UNMAPPED $req"
  fi
done
echo "Traced: $MAPPED/$TOTAL requirements have mapped tests"
if [ -n "$UNMAPPED" ]; then
  echo "WARN: Unmapped requirements:$UNMAPPED"
fi
echo "PASS: Traceability gate complete"
exit 0
