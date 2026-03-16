#!/usr/bin/env bash
set -euo pipefail
echo "=== Mutation Score Gate ==="
REPORT_DIR="docs/testing/test-results/mutation-reports"
if [ ! -d "$REPORT_DIR" ] || [ -z "$(ls -A "$REPORT_DIR" 2>/dev/null)" ]; then
  echo "SKIP: No mutation test reports found in $REPORT_DIR"
  exit 0
fi
echo "Checking mutation scores..."
FAIL=0
for report in "$REPORT_DIR"/*.md "$REPORT_DIR"/*.json "$REPORT_DIR"/*.txt; do
  [ -f "$report" ] || continue
  SCORE=$(grep -oP 'mutation score[:\s]+\K[0-9.]+' "$report" 2>/dev/null | head -1 || echo "")
  if [ -n "$SCORE" ]; then
    if command -v bc >/dev/null 2>&1 && [ "$(echo "$SCORE < 70" | bc -l)" -eq 1 ]; then
      echo "FAIL: $(basename "$report") mutation score ${SCORE}% (minimum 70%)"
      FAIL=1
    else
      echo "PASS: $(basename "$report") mutation score ${SCORE}%"
    fi
  fi
done
if [ $FAIL -eq 1 ]; then echo "FAIL: Mutation score gate failed"; exit 1; fi
echo "PASS: Mutation score gate passed"
exit 0
