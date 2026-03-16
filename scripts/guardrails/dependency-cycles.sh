#!/bin/bash
# Detects dependency cycles between services
echo "### Dependency Cycle Detection"

ISSUES=0

# Build adjacency list from import statements in design files
declare -A DEPS

while IFS= read -r -d '' f; do
    service=$(echo "$f" | grep -oP 'per-service/\K[^/]+' || true)
    if [ -z "$service" ]; then
        continue
    fi
    imports=$(grep -oP 'services/\K[^/"]+' "$f" 2>/dev/null | sort -u || true)
    for imp in $imports; do
        if [ "$imp" != "$service" ]; then
            echo "EDGE: $service -> $imp"
            # Simple cycle detection: if B already depends on A, A->B is a cycle
            if echo "${DEPS[$imp]:-}" | grep -qw "$service" 2>/dev/null; then
                echo "FAIL: Circular dependency detected: $service <-> $imp"
                ISSUES=$((ISSUES + 1))
            fi
            DEPS[$service]="${DEPS[$service]:-} $imp"
        fi
    done
done < <(find docs/detailed-design/components/per-service -name "*.go" -print0 2>/dev/null)

if [ "$ISSUES" -eq 0 ] && [ -z "$(find docs/detailed-design/components/per-service -name '*.go' 2>/dev/null)" ]; then
    echo "No Go files found to check for cycles."
    exit 0
fi

echo "Found $ISSUES dependency cycles."
[ "$ISSUES" -eq 0 ] || exit 1
