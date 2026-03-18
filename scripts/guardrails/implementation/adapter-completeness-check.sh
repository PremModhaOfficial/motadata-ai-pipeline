#!/bin/bash
# adapter-completeness-check.sh — Verifies adapter directories contain
# Go implementations, not just migration SQL files or empty stubs.
#
# Source: IMP-014 (feedback-run-2)
# Rationale: Implementation phase produced adapter directories with only
# migration .sql files. compile-check passed because empty packages compile.
# Integration tests fell back to raw SQL.
#
# Usage: ./adapter-completeness-check.sh [src_dir]

set -euo pipefail

SRC_DIR="${1:-src}"
EXIT_CODE=0
SERVICES_CHECKED=0
SERVICES_INCOMPLETE=0

echo "==> Adapter Completeness Check"

for adapter_dir in "$SRC_DIR"/internal/*/adapters/; do
    [ -d "$adapter_dir" ] || continue
    service=$(echo "$adapter_dir" | sed 's|.*/internal/\(.*\)/adapters/|\1|')
    SERVICES_CHECKED=$((SERVICES_CHECKED + 1))

    # Find Go files (excluding tests and migrations)
    go_files=$(find "$adapter_dir" -name "*.go" ! -name "*_test.go" ! -path "*/migrations/*" 2>/dev/null || true)

    if [ -z "$go_files" ]; then
        echo "  WARN: $service/adapters/ has no .go implementation files (only migrations/stubs)"
        SERVICES_INCOMPLETE=$((SERVICES_INCOMPLETE + 1))
        EXIT_CODE=1
        continue
    fi

    # Check if any Go file has actual function declarations
    has_funcs=false
    for f in $go_files; do
        if grep -q '^func ' "$f" 2>/dev/null; then
            has_funcs=true
            break
        fi
    done

    if [ "$has_funcs" = false ]; then
        echo "  WARN: $service/adapters/ has .go files but no function declarations (skeleton only)"
        SERVICES_INCOMPLETE=$((SERVICES_INCOMPLETE + 1))
        EXIT_CODE=1
    else
        echo "  PASS: $service/adapters/ has implementations"
    fi
done

echo ""
echo "Services checked: $SERVICES_CHECKED"
echo "Services incomplete: $SERVICES_INCOMPLETE"

if [ $EXIT_CODE -ne 0 ]; then
    echo "FAIL: $SERVICES_INCOMPLETE service(s) have incomplete adapter implementations"
else
    echo "PASS: All adapter directories have implementations"
fi

exit $EXIT_CODE
