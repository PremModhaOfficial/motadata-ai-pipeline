#!/bin/bash
# empty-stub-check.sh — Detect functional stubs returning hardcoded empty collections
# Created by learning-engine run f6199858 based on DEF-007 (SLA timer broken by empty tenantIDsFn)
# These stubs bypass ErrNotImplemented guardrail and produce valid-looking but non-functional results

set -euo pipefail

SRC_DIR="${1:-src/services}"
EXIT_CODE=0

# Check for empty slice/map returns in application layer
count=$(grep -rn 'return \[\].*{}' "$SRC_DIR"/*/internal/application/ --include="*.go" 2>/dev/null | wc -l)

if [ "$count" -gt 0 ]; then
  echo "FAIL: $count empty-collection stubs found in application layer"
  echo "---"
  grep -rn 'return \[\].*{}' "$SRC_DIR"/*/internal/application/ --include="*.go" 2>/dev/null
  echo "---"
  echo "Empty-collection stubs silently pass ErrNotImplemented checks but produce non-functional behavior."
  echo "Replace with: return nil, fmt.Errorf(\"not implemented: requires NATS RPC to <service>\")"
  EXIT_CODE=1
fi

# Also check for nil,nil returns in service methods (another form of silent stub)
nil_count=$(grep -rn 'return nil, nil' "$SRC_DIR"/*/internal/application/ --include="*.go" 2>/dev/null | grep -v '_test.go' | wc -l)

if [ "$nil_count" -gt 0 ]; then
  echo "WARNING: $nil_count nil,nil returns found in application layer (potential silent stubs)"
  grep -rn 'return nil, nil' "$SRC_DIR"/*/internal/application/ --include="*.go" 2>/dev/null | grep -v '_test.go'
fi

if [ "$EXIT_CODE" -eq 0 ]; then
  echo "PASS: No empty-collection stubs in application layer"
fi

exit $EXIT_CODE
