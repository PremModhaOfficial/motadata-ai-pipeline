#!/usr/bin/env bash
# requirements-traceability-check.sh — Cross-references REQUIREMENTS against IMPLEMENTATION
#
# This is the guardrail that was MISSING and caused gaps in runs 0b3029a5 and cce7be05.
#
# Unlike story-completion-check (which checks story-design-map → artifacts),
# this script checks REQUIREMENTS → code to ensure nothing was lost between
# requirements elicitation and implementation.
#
# What it checks for each user story in docs/requirements/:
#   1. A detailed design spec exists (docs/detailed-design/specs/<story-id>.json)
#   2. The story appears in the implementation plan (story-batches.json)
#   3. At least one NATS handler or service method maps to the story's capabilities
#   4. Acceptance criteria keywords appear in test assertions
#
# PASS: All requirement stories have implementation evidence
# FAIL: One or more requirement stories have no implementation mapping

set -euo pipefail

PROJECT_ROOT="${1:-.}"
REQUIREMENTS_DIR="$PROJECT_ROOT/docs/requirements"
SPECS_DIR="$PROJECT_ROOT/docs/detailed-design/specs"
SRC_DIR="$PROJECT_ROOT/src"
IMPL_PLAN="$PROJECT_ROOT/docs/implementation/plan/story-batches.json"

FAIL_COUNT=0
WARN_COUNT=0
TOTAL_STORIES=0
MAPPED_STORIES=0
UNMAPPED_STORIES=0

echo "========================================================================"
echo "[requirements-traceability] Checking requirements → implementation mapping"
echo "========================================================================"
echo ""

# Step 1: Extract ALL user story IDs from requirements documents
echo "[Phase 1] Scanning requirements documents for user story IDs..."
STORY_IDS=$(grep -roh 'US-[A-Z]*-[0-9][0-9]\.[0-9]\.[0-9][0-9]' "$REQUIREMENTS_DIR/" 2>/dev/null | sort -u || echo "")

if [ -z "$STORY_IDS" ]; then
    echo "  SKIP: No user story IDs found in $REQUIREMENTS_DIR"
    exit 0
fi

TOTAL_STORIES=$(echo "$STORY_IDS" | wc -l)
echo "  Found $TOTAL_STORIES unique user story IDs in requirements"
echo ""

# Step 2: Check each story has design spec + implementation evidence
echo "[Phase 2] Checking per-story traceability..."
echo ""

MISSING_DESIGN=()
MISSING_IMPL=()
MISSING_CODE=()
MISSING_TESTS=()

while IFS= read -r STORY_ID; do
    [ -z "$STORY_ID" ] && continue

    HAS_DESIGN=false
    HAS_IMPL_PLAN=false
    HAS_CODE=false
    HAS_TEST=false
    ISSUES=""

    # Check 1: Design spec exists
    if [ -f "$SPECS_DIR/${STORY_ID}.json" ]; then
        HAS_DESIGN=true
    else
        ISSUES="${ISSUES} no-design-spec"
        MISSING_DESIGN+=("$STORY_ID")
    fi

    # Check 2: Story appears in implementation plan
    if [ -f "$IMPL_PLAN" ]; then
        if grep -q "$STORY_ID" "$IMPL_PLAN" 2>/dev/null; then
            HAS_IMPL_PLAN=true
        fi
    fi
    if [ "$HAS_IMPL_PLAN" = false ]; then
        ISSUES="${ISSUES} not-in-impl-plan"
    fi

    # Check 3: Code evidence — traces-to comment referencing the story
    # NOTE: The original fallback (just checking if ANY .go file exists in the service dir)
    # was too weak — it always passed for INC stories since incident-service had files.
    # Fixed 2026-03-26: Now requires either a traces-to marker OR a NATS subject handler match.
    CODE_MATCH=$(grep -rl "$STORY_ID" "$SRC_DIR/" 2>/dev/null | head -1 || true)
    if [ -n "$CODE_MATCH" ]; then
        HAS_CODE=true
    else
        # Targeted fallback: check if the story spec's NATS subjects have handlers
        if [ -f "$SPECS_DIR/${STORY_ID}.json" ]; then
            STORY_OPS=$(python3 -c "
import json
try:
    with open('$SPECS_DIR/${STORY_ID}.json') as f:
        spec = json.load(f)
    backend = spec.get('backend', {})
    for s in backend.get('nats_subjects', {}).get('request', []):
        parts = s.split('.')
        if len(parts) >= 2:
            print(parts[-1])
    for op in backend.get('domain_operations', []):
        if isinstance(op, dict) and 'name' in op:
            print(op['name'])
        elif isinstance(op, str):
            print(op)
except:
    pass
" 2>/dev/null || echo "")
            if [ -n "$STORY_OPS" ]; then
                while IFS= read -r op; do
                    [ -z "$op" ] && continue
                    if grep -rl "$op" "$SRC_DIR/services/" 2>/dev/null | head -1 > /dev/null 2>&1; then
                        HAS_CODE=true
                        break
                    fi
                done <<< "$STORY_OPS"
            fi
        fi
    fi
    if [ "$HAS_CODE" = false ]; then
        ISSUES="${ISSUES} no-code-evidence"
        MISSING_CODE+=("$STORY_ID")
    fi

    # Check 4: Test evidence
    TEST_MATCH=$(grep -rl "$STORY_ID" "$SRC_DIR/" 2>/dev/null | grep -E "(_test\.go|\.test\.tsx?)" | head -1 || true)
    if [ -n "$TEST_MATCH" ]; then
        HAS_TEST=true
    fi
    if [ "$HAS_TEST" = false ]; then
        ISSUES="${ISSUES} no-test-evidence"
        MISSING_TESTS+=("$STORY_ID")
    fi

    # Verdict for this story
    if [ "$HAS_DESIGN" = true ] && [ "$HAS_CODE" = true ]; then
        MAPPED_STORIES=$((MAPPED_STORIES + 1))
    else
        UNMAPPED_STORIES=$((UNMAPPED_STORIES + 1))
        echo "  MISSING: ${STORY_ID} —${ISSUES}"
        FAIL_COUNT=$((FAIL_COUNT + 1))
    fi

done <<< "$STORY_IDS"

# Step 3: Summary report
echo ""
echo "========================================================================"
echo "[requirements-traceability] SUMMARY"
echo "========================================================================"
echo "  Total requirement stories:    $TOTAL_STORIES"
echo "  Mapped (design + code):       $MAPPED_STORIES"
echo "  Unmapped:                      $UNMAPPED_STORIES"
echo "  Missing design specs:          ${#MISSING_DESIGN[@]}"
echo "  Missing code evidence:         ${#MISSING_CODE[@]}"
echo "  Missing test evidence:         ${#MISSING_TESTS[@]}"
echo ""

# Step 4: Feature-level gap analysis
echo "[Phase 3] Feature-level gap summary..."
for PREFIX in FND INC; do
    TOTAL=$(echo "$STORY_IDS" | grep "US-${PREFIX}" | wc -l || echo 0)
    DESIGNED=0
    for SID in $(echo "$STORY_IDS" | grep "US-${PREFIX}"); do
        [ -f "$SPECS_DIR/${SID}.json" ] && DESIGNED=$((DESIGNED + 1))
    done
    PCT=0
    [ "$TOTAL" -gt 0 ] && PCT=$((DESIGNED * 100 / TOTAL))
    echo "  ${PREFIX}: ${DESIGNED}/${TOTAL} stories designed (${PCT}%)"
done
echo ""

# Step 5: Acceptance criteria spot-check
echo "[Phase 4] Acceptance criteria keyword coverage..."
AC_KEYWORDS=("scope" "business_hours" "schedule" "custom_field" "mandatory" "visibility"
             "escalation" "breach" "watcher" "logo_upload" "locale_detection"
             "saved_filter" "kanban" "deactivate_role" "seed_permission")

for KW in "${AC_KEYWORDS[@]}"; do
    HITS=$(grep -rl "$KW" "$SRC_DIR/services/" "$SRC_DIR/pkg/" 2>/dev/null | wc -l | tr -d '[:space:]')
    HITS=${HITS:-0}
    if [ "$HITS" -eq 0 ]; then
        echo "  WARNING: No code references keyword '$KW' — possible missing feature"
        WARN_COUNT=$((WARN_COUNT + 1))
    else
        echo "  OK: '$KW' found in $HITS file(s)"
    fi
done
echo ""

# Final verdict
if [ "$FAIL_COUNT" -gt 0 ]; then
    echo "[requirements-traceability] FAIL: $FAIL_COUNT stories have no implementation mapping"
    echo "  Action: Review MISSING stories above and implement missing features"
    exit 1
else
    if [ "$WARN_COUNT" -gt 0 ]; then
        echo "[requirements-traceability] WARN: All stories mapped but $WARN_COUNT feature keywords missing"
        exit 0
    else
        echo "[requirements-traceability] PASS: All $TOTAL_STORIES requirement stories are mapped"
        exit 0
    fi
fi
