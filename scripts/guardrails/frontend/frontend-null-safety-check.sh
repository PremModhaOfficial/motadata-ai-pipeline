#!/usr/bin/env bash
# frontend-null-safety-check.sh — Detects unsafe array access on potentially undefined values
#
# Catches the pattern that caused 4 production crashes:
#   user.roles.length  → undefined.length → TypeError
#   group.members.map  → undefined.map   → TypeError
#
# PASS: All array access uses ?. or ?? guard
# FAIL: Unsafe .length/.map/.filter/.forEach on API response fields

set -euo pipefail

FRONTEND_DIR="${1:-src/frontend/src}"
FAIL_COUNT=0
WARN_COUNT=0

echo "[frontend-null-safety] Scanning ${FRONTEND_DIR} for unsafe array access..."

# Patterns to check: accessing .length, .map(, .filter(, .forEach(, .find(, .some(, .every(, .reduce(
# on object properties that could be undefined (e.g., user.roles.length but NOT const arr = []; arr.length)
# Focus on TSX files where API data is rendered

while IFS= read -r file; do
    # Skip test files, type files, and node_modules
    [[ "$file" == *"test"* || "$file" == *"spec"* || "$file" == *"node_modules"* || "$file" == *"types/"* ]] && continue

    # Find lines with .property.length or .property.map( etc. without optional chaining or nullish coalescing
    # Pattern: word.word.length or word.word.map( — where the middle property could be undefined
    while IFS= read -r match; do
        # Skip lines that already have ?? or ?. guards
        if echo "$match" | grep -qE '\?\?|\?\.' ; then
            continue
        fi
        # Skip lines that are type definitions or imports
        if echo "$match" | grep -qE '^\s*(import|export\s+interface|export\s+type|type\s|interface\s)' ; then
            continue
        fi
        # Skip lines operating on local arrays (const/let/var assignments)
        if echo "$match" | grep -qE '^\s*(const|let|var)\s' ; then
            continue
        fi
        # Skip hardcoded arrays like ENTITIES.map, ACTIONS.map, navItems.map
        if echo "$match" | grep -qE '(ENTITIES|ACTIONS|SCOPES|navItems|widgets|entries|Object\.|Array\.|params|endpoints|results)\.' ; then
            continue
        fi

        echo "  FAIL: ${file}: ${match}"
        FAIL_COUNT=$((FAIL_COUNT + 1))
    done < <(grep -nE '\.[a-z_]+\.(length|map\(|filter\(|forEach\(|find\(|some\(|every\(|reduce\()' "$file" 2>/dev/null || true)
done < <(find "$FRONTEND_DIR" -name "*.tsx" -o -name "*.ts" | sort)

echo ""
if [ "$FAIL_COUNT" -gt 0 ]; then
    echo "[frontend-null-safety] FAIL: ${FAIL_COUNT} unsafe array access patterns found"
    echo "  Fix: Use (obj.prop ?? []).length or obj.prop?.length or guard with if (obj.prop)"
    exit 1
else
    echo "[frontend-null-safety] PASS: No unsafe array access patterns detected"
    exit 0
fi
