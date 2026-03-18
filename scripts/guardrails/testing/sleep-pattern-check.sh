#!/usr/bin/env bash
# sleep-pattern-check.sh — Detects time.Sleep in test files that cause CI flakiness
# Source: IMP-005 from feedback-run-2, flagged by SDET review (SDET-001) and testing retrospective
# Created by: learning-engine agent (feedback-run-2)
#
# time.Sleep in test files introduces non-deterministic timing dependencies.
# Under CI load, fixed sleeps cause false test failures.
# Preferred patterns: channel-based waiting with timeout, require.Eventually, polling loops.
#
# Whitelist: Add "// sleep-ok" comment on the same line to suppress for intentional sleeps.

set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PROJECT_ROOT="$(cd "$SCRIPT_DIR/../../.." && pwd)"

SRC_DIR="$PROJECT_ROOT/src"
E2E_DIR="$PROJECT_ROOT/e2e"

VIOLATIONS=0
VIOLATION_LIST=""

for dir in "$SRC_DIR" "$E2E_DIR"; do
    if [ ! -d "$dir" ]; then
        continue
    fi

    while IFS= read -r line; do
        VIOLATIONS=$((VIOLATIONS + 1))
        VIOLATION_LIST="${VIOLATION_LIST}${line}"$'\n'
    done < <(grep -rn 'time\.Sleep' --include='*_test.go' "$dir" 2>/dev/null | grep -v '// sleep-ok' || true)
done

echo "=== Sleep Pattern Check ==="
if [ "$VIOLATIONS" -eq 0 ]; then
    echo "PASS: No time.Sleep patterns found in test files (or all whitelisted with // sleep-ok)"
    exit 0
else
    echo "WARN: Found $VIOLATIONS time.Sleep pattern(s) in test files:"
    echo ""
    echo "$VIOLATION_LIST"
    echo ""
    echo "Recommendation: Replace time.Sleep with channel-based waiting, require.Eventually,"
    echo "or polling loops with timeout. Add '// sleep-ok' comment to whitelist intentional sleeps."
    echo ""
    echo "Examples of preferred patterns:"
    echo "  // Channel-based waiting"
    echo "  select {"
    echo "  case msg := <-ch:"
    echo "      // process"
    echo "  case <-time.After(5 * time.Second):"
    echo "      t.Fatal(\"timeout waiting for message\")"
    echo "  }"
    exit 1
fi
