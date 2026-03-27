#!/usr/bin/env bash
# redis-absence-check.sh — Verifies architecture artifacts do not contain Redis/ElastiCache
# when NATS KV is the resolved caching strategy
# Source: IMP-R4-006, CTO B1 — 4 consecutive runs of Redis conflict
# Phase: Architecture Wave 3
set -euo pipefail

ARCH_DIR="docs/architecture"
DECISION_LOG="$ARCH_DIR/decisions/decision-log.jsonl"

# Step 1: Check if NATS KV is the resolved caching strategy
if [ ! -f "$DECISION_LOG" ]; then
  echo "SKIP: No decision log found at $DECISION_LOG"
  exit 0
fi

NATS_KV_RESOLVED=$(grep -ci 'nats.*kv\|kv.*store\|kv.*cache' "$DECISION_LOG" 2>/dev/null || echo "0")
if [ "$NATS_KV_RESOLVED" -eq 0 ]; then
  echo "SKIP: No NATS KV caching resolution found in decision log"
  exit 0
fi

# Step 2: Grep architecture design artifacts for Redis/ElastiCache/Valkey
# Exclude: decision log entries (may reference Redis as rejected), review files
VIOLATIONS=()
for file in $(find "$ARCH_DIR" -name "*.md" -o -name "*.yaml" -o -name "*.yml" -o -name "*.json" 2>/dev/null | grep -v decisions/ | grep -v reviews/); do
  HITS=$(grep -inE 'redis|elasticache|valkey|memcached' "$file" 2>/dev/null || true)
  if [ -n "$HITS" ]; then
    VIOLATIONS+=("$file: $(echo "$HITS" | head -3)")
  fi
done

if [ ${#VIOLATIONS[@]} -eq 0 ]; then
  echo "PASS: No Redis/ElastiCache references in architecture design artifacts"
  exit 0
else
  echo "FAIL: Redis/ElastiCache/Valkey found in architecture artifacts (NATS KV is the resolved strategy)"
  for v in "${VIOLATIONS[@]}"; do
    echo "  $v"
  done
  exit 1
fi
