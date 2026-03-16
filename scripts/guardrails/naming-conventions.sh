#!/bin/bash
# Validates Go naming conventions in design files
echo "### Naming Convention Checks"

ISSUES=0

# Check for stuttering (package.PackageXxx)
while IFS= read -r -d '' f; do
    pkg=$(grep -oP 'package \K\w+' "$f" 2>/dev/null || true)
    if [ -n "$pkg" ]; then
        # Capitalize first letter for stutter check
        pkg_upper="$(echo "${pkg:0:1}" | tr '[:lower:]' '[:upper:]')${pkg:1}"
        stutters=$(grep -nP "type ${pkg_upper}\w+" "$f" 2>/dev/null || true)
        if [ -n "$stutters" ]; then
            echo "WARN: Stuttering in $f: $stutters"
            ISSUES=$((ISSUES + 1))
        fi
    fi
done < <(find docs/detailed-design -name "*.go" -print0 2>/dev/null)

# Check for wrong acronym casing (Id instead of ID, Url instead of URL)
while IFS= read -r -d '' f; do
    bad=$(grep -nP '\b(Id|Url|Http|Api|Sql|Jwt|Dto|Uuid)\b' "$f" 2>/dev/null || true)
    if [ -n "$bad" ]; then
        echo "WARN: Incorrect acronym casing in $f:"
        echo "$bad"
        ISSUES=$((ISSUES + 1))
    fi
done < <(find docs/detailed-design -name "*.go" -o -name "*.md" -print0 2>/dev/null)

echo "Found $ISSUES naming issues."
[ "$ISSUES" -eq 0 ] || exit 1
