#!/usr/bin/env bash
# frontend-stub-detection-check.sh — Detects stub/placeholder frontend pages
#
# A page that contains only a title and a TODO comment is NOT implemented.
# This guardrail catches pages that were scaffolded but never filled in.
#
# Checks:
#   1. Page files under 30 lines containing TODO/placeholder comments
#   2. Page files with no real interactive JSX (forms, tables, buttons with handlers)
#
# PASS: All page files have real content
# FAIL: One or more pages are stubs

set -euo pipefail

PROJECT_ROOT="${1:-.}"
FRONTEND_DIR="$PROJECT_ROOT/src/frontend"

FAIL_COUNT=0
TOTAL_PAGES=0

echo "[frontend-stub-detection] Checking for stub/placeholder pages..."

if [ ! -d "$FRONTEND_DIR" ]; then
    echo "  SKIP: No frontend directory found"
    exit 0
fi

# Find all page components
PAGE_FILES=$(find "$FRONTEND_DIR" -path "*/pages/*.tsx" -type f 2>/dev/null | sort)

if [ -z "$PAGE_FILES" ]; then
    echo "  SKIP: No page files found"
    exit 0
fi

while IFS= read -r page_file; do
    [ -z "$page_file" ] && continue
    TOTAL_PAGES=$((TOTAL_PAGES + 1))

    BASENAME=$(basename "$page_file")
    LINE_COUNT=$(wc -l < "$page_file")

    # Check 1: Small file with TODO/placeholder
    if [ "$LINE_COUNT" -le 30 ]; then
        HAS_TODO=$(grep -ciE "TODO|placeholder|coming soon|not yet|stub" "$page_file" 2>/dev/null || echo "0")
        if [ "$HAS_TODO" -gt 0 ]; then
            echo "  STUB: $BASENAME ($LINE_COUNT lines) — contains TODO/placeholder"
            FAIL_COUNT=$((FAIL_COUNT + 1))
            continue
        fi
    fi

    # Check 2: File has no interactive elements (forms, tables, buttons with onClick, inputs)
    HAS_INTERACTIVE=$(grep -cE "onClick|onSubmit|onChange|onBlur|useMutation|useQuery|Table|Form|Input|Select|Dialog" "$page_file" 2>/dev/null | tail -1 || echo "0")
    HAS_INTERACTIVE="${HAS_INTERACTIVE:-0}"
    if [ "$HAS_INTERACTIVE" -eq 0 ] && [ "$LINE_COUNT" -le 40 ]; then
        echo "  MINIMAL: $BASENAME ($LINE_COUNT lines) — no interactive elements or data fetching"
        FAIL_COUNT=$((FAIL_COUNT + 1))
        continue
    fi

done <<< "$PAGE_FILES"

echo ""
echo "  Total pages: $TOTAL_PAGES"
echo "  Stubs/minimal: $FAIL_COUNT"

if [ "$FAIL_COUNT" -gt 0 ]; then
    echo ""
    echo "[frontend-stub-detection] FAIL: $FAIL_COUNT of $TOTAL_PAGES pages are stubs or minimal placeholders"
    echo "  Fix: Implement real functionality (data fetching, forms, tables) in stub pages"
    exit 1
else
    echo ""
    echo "[frontend-stub-detection] PASS: All $TOTAL_PAGES pages have real content"
    exit 0
fi
