#!/usr/bin/env bash
# middleware-wiring-check.sh — Verifies all NATS handler registrations use middleware chain
# Source: IMP-R4-003, BP-025/026/029/030/031 — middleware absent in 4 consecutive runs
# Phase: Implementation Wave 4
set -euo pipefail

PASS=true
FINDINGS=()

# Find all handler.go files in services
HANDLER_FILES=$(find src/services/*/internal/adapters/nats/ -name "*.go" 2>/dev/null || true)
if [ -z "$HANDLER_FILES" ]; then
  echo "SKIP: No NATS handler files found in src/services/"
  exit 0
fi

for file in $HANDLER_FILES; do
  # Check for QueueSubscribe/QueueSubscribeRequest calls
  RAW_SUBS=$(grep -n 'QueueSubscribe\|QueueSubscribeRequest' "$file" 2>/dev/null || true)
  if [ -n "$RAW_SUBS" ]; then
    # Check if middleware.Chain is used in the same file
    HAS_MIDDLEWARE=$(grep -c 'middleware\.Chain\|middleware\.Apply' "$file" 2>/dev/null || echo "0")
    if [ "$HAS_MIDDLEWARE" -eq 0 ]; then
      PASS=false
      FINDINGS+=("FAIL: $file registers handlers without middleware.Chain()")
    fi
  fi

  # Check for context.Background() usage in handler files (should use middleware-derived context)
  BG_CTX=$(grep -n 'context\.Background()' "$file" 2>/dev/null || true)
  if [ -n "$BG_CTX" ]; then
    echo "WARN: $file uses context.Background() — should use middleware-derived context"
    echo "$BG_CTX" | head -5
  fi
done

if [ "$PASS" = true ]; then
  echo "PASS: All handler registrations use middleware chain"
  exit 0
else
  echo "FAIL: Handler registrations found without middleware chain"
  for f in "${FINDINGS[@]}"; do
    echo "  $f"
  done
  exit 1
fi
