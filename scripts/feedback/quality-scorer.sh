#!/usr/bin/env bash
set -euo pipefail
# Usage: quality-scorer.sh <agent-name> <phase> [run-id]
# Computes quality score (0.0-1.0) for an agent's output in a given phase.
# Reads: decision logs, review files, guardrail reports
# Formula: completeness(25%) + review_severity(30%) + guardrail_pass(20%) + rework(15%) + downstream(10%)

AGENT="${1:?Usage: quality-scorer.sh <agent-name> <phase> [run-id]}"
PHASE="${2:?Usage: quality-scorer.sh <agent-name> <phase> [run-id]}"
RUN_ID="${3:-unknown}"

echo "=== Quality Scorer: $AGENT ($PHASE) ==="

# 1. Completeness (25%) — check if agent produced output files
MANIFEST="docs/${PHASE}/state/run-manifest.json"
if [ -f "$MANIFEST" ]; then
  EXPECTED_OUTPUTS=$(python3 -c "
import json, sys
try:
  m = json.load(open('$MANIFEST'))
  for w in m.get('waves', {}).values():
    a = w.get('agents', {}).get('$AGENT', {})
    outputs = a.get('outputs', [])
    total = len(outputs)
    existing = sum(1 for o in outputs if __import__('os').path.exists(o))
    print(f'{existing}/{total}' if total > 0 else '0/0')
    sys.exit(0)
  print('0/0')
except: print('0/0')
" 2>/dev/null || echo "0/0")
  COMP_NUM=$(echo "$EXPECTED_OUTPUTS" | cut -d/ -f1)
  COMP_DEN=$(echo "$EXPECTED_OUTPUTS" | cut -d/ -f2)
  if [ "$COMP_DEN" -gt 0 ] 2>/dev/null; then
    COMPLETENESS=$(python3 -c "print(round($COMP_NUM / $COMP_DEN, 2))" 2>/dev/null || echo "1.0")
  else
    COMPLETENESS="1.0"
  fi
else
  COMPLETENESS="1.0"
fi

# 2. Review severity (30%) — count critical+high findings against this agent
REVIEW_DIR="docs/${PHASE}/reviews"
CRIT_HIGH=0
if [ -d "$REVIEW_DIR" ]; then
  CRIT_HIGH=$(grep -ril "$AGENT\|$(echo $AGENT | tr '-' ' ')" "$REVIEW_DIR"/*.md 2>/dev/null | xargs grep -ci 'CRITICAL\|critical\|BLOCKER\|blocker' 2>/dev/null | awk -F: '{s+=$2}END{print s+0}' || echo "0")
  HIGH=$(grep -ril "$AGENT\|$(echo $AGENT | tr '-' ' ')" "$REVIEW_DIR"/*.md 2>/dev/null | xargs grep -ci '\bHIGH\b' 2>/dev/null | awk -F: '{s+=$2}END{print s+0}' || echo "0")
  CRIT_HIGH=$((CRIT_HIGH + HIGH))
fi
REVIEW_SCORE=$(python3 -c "print(round(max(0, 1.0 - ($CRIT_HIGH * 0.2)), 2))" 2>/dev/null || echo "1.0")

# 3. Guardrail pass rate (20%)
GUARDRAIL_REPORT="docs/${PHASE}/reviews/guardrail-report.md"
if [ -f "$GUARDRAIL_REPORT" ]; then
  PASS_COUNT=$(grep -c '| PASS |' "$GUARDRAIL_REPORT" 2>/dev/null || echo "0")
  FAIL_COUNT=$(grep -c '| FAIL |' "$GUARDRAIL_REPORT" 2>/dev/null || echo "0")
  TOTAL_GATES=$((PASS_COUNT + FAIL_COUNT))
  if [ "$TOTAL_GATES" -gt 0 ]; then
    GUARDRAIL_SCORE=$(python3 -c "print(round($PASS_COUNT / $TOTAL_GATES, 2))" 2>/dev/null || echo "1.0")
  else
    GUARDRAIL_SCORE="1.0"
  fi
else
  GUARDRAIL_SCORE="1.0"
fi

# 4. Rework (15%) — check retry count
if [ -f "$MANIFEST" ]; then
  RETRIES=$(python3 -c "
import json
m = json.load(open('$MANIFEST'))
for w in m.get('waves', {}).values():
  a = w.get('agents', {}).get('$AGENT', {})
  print(a.get('retries', 0))
  exit()
print(0)
" 2>/dev/null || echo "0")
else
  RETRIES=0
fi
case $RETRIES in
  0) REWORK_SCORE="1.0" ;;
  1) REWORK_SCORE="0.5" ;;
  *) REWORK_SCORE="0.0" ;;
esac

# 5. Downstream impact (10%) — count assumption flags
CONTEXT_DIR="docs/${PHASE}/context"
ASSUMPTIONS=0
if [ -d "$CONTEXT_DIR" ]; then
  ASSUMPTIONS=$(grep -ri "ASSUMPTION.*$AGENT\|pending.*$AGENT" "$CONTEXT_DIR"/*.md 2>/dev/null | wc -l || echo "0")
fi
DOWNSTREAM_SCORE=$(python3 -c "print(round(max(0, 1.0 - ($ASSUMPTIONS * 0.15)), 2))" 2>/dev/null || echo "1.0")

# Composite score
QUALITY_SCORE=$(python3 -c "
c = float('$COMPLETENESS')
r = float('$REVIEW_SCORE')
g = float('$GUARDRAIL_SCORE')
w = float('$REWORK_SCORE')
d = float('$DOWNSTREAM_SCORE')
score = c * 0.25 + r * 0.30 + g * 0.20 + w * 0.15 + d * 0.10
print(round(score, 2))
" 2>/dev/null || echo "0.0")

echo "  Completeness (25%): $COMPLETENESS"
echo "  Review severity (30%): $REVIEW_SCORE (${CRIT_HIGH} critical+high findings)"
echo "  Guardrail pass (20%): $GUARDRAIL_SCORE"
echo "  Rework (15%): $REWORK_SCORE (${RETRIES} retries)"
echo "  Downstream (10%): $DOWNSTREAM_SCORE (${ASSUMPTIONS} assumption flags)"
echo "  ────────────────────"
echo "  QUALITY SCORE: $QUALITY_SCORE"

if python3 -c "exit(0 if float('$QUALITY_SCORE') < 0.6 else 1)" 2>/dev/null; then
  echo "  STATUS: NEEDS-ATTENTION (below 0.6 threshold)"
fi
