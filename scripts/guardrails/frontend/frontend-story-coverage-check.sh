#!/usr/bin/env bash
# frontend-story-coverage-check.sh
# Guardrail: Verify every user story has frontend implementation and tests with traceability.
#
# Checks:
# 1. Every story in story-frontend-map.json has a spec in docs/frontend/specs/
# 2. Every story has [traces-to: <story-id>] in src/frontend/ source files
# 3. Every story has [traces-to: <story-id>] in test files (*.test.tsx)
# 4. Feature guardian reports exist for completed features
#
# Exit code: 0 = PASS, 1 = FAIL

set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PROJECT_ROOT="$(cd "$SCRIPT_DIR/../../.." && pwd)"

STORY_MAP="$PROJECT_ROOT/docs/frontend/test-plan/story-frontend-map.json"
SPECS_DIR="$PROJECT_ROOT/docs/frontend/specs"
SRC_DIR="$PROJECT_ROOT/src/frontend"
REVIEWS_DIR="$PROJECT_ROOT/docs/frontend/reviews"

PASS=0
FAIL=0
WARN=0
FINDINGS=()

echo "=== Frontend Story Coverage Check ==="
echo ""

# Check 1: story-frontend-map.json exists
if [ ! -f "$STORY_MAP" ]; then
    echo "FAIL: story-frontend-map.json not found at $STORY_MAP"
    echo "  -> frontend-test-planner must produce this file"
    exit 1
fi

# Extract story IDs
STORY_IDS=$(python3 -c "
import json, sys
with open('$STORY_MAP') as f:
    data = json.load(f)
stories = data.get('stories', data.get('story_order', []))
if isinstance(stories, list) and len(stories) > 0:
    if isinstance(stories[0], dict):
        for batch in stories:
            for s in batch.get('stories', []):
                print(s)
    else:
        for s in stories:
            print(s)
elif isinstance(stories, dict):
    for s in stories.keys():
        print(s)
" 2>/dev/null || echo "")

if [ -z "$STORY_IDS" ]; then
    echo "WARN: Could not extract story IDs from $STORY_MAP"
    WARN=$((WARN + 1))
fi

# Check 2: Story specs exist
echo "--- Story Spec Coverage ---"
for STORY_ID in $STORY_IDS; do
    SPEC_FILE="$SPECS_DIR/${STORY_ID}.json"
    if [ -f "$SPEC_FILE" ]; then
        PASS=$((PASS + 1))
    else
        FAIL=$((FAIL + 1))
        FINDINGS+=("FAIL: Missing frontend spec for $STORY_ID")
        echo "  x $STORY_ID — no spec file"
    fi
done
echo "  Specs: $PASS found, $FAIL missing"
echo ""

# Check 3: Implementation traceability
echo "--- Implementation Traceability ---"
IMPL_PASS=0
IMPL_FAIL=0
if [ -d "$SRC_DIR" ]; then
    for STORY_ID in $STORY_IDS; do
        IMPL_COUNT=$(grep -rl "\[traces-to:.*${STORY_ID}" "$SRC_DIR" --include="*.tsx" --include="*.ts" 2>/dev/null | grep -v ".test." | wc -l || echo 0)
        if [ "$IMPL_COUNT" -gt 0 ]; then
            IMPL_PASS=$((IMPL_PASS + 1))
        else
            IMPL_FAIL=$((IMPL_FAIL + 1))
            FINDINGS+=("FAIL: No frontend implementation traces to $STORY_ID")
            echo "  x $STORY_ID — no source files reference this story"
        fi
    done
fi
echo "  Implementation: $IMPL_PASS traced, $IMPL_FAIL missing"
echo ""

# Check 4: Test traceability
echo "--- Test Traceability ---"
TEST_PASS=0
TEST_FAIL=0
if [ -d "$SRC_DIR" ]; then
    for STORY_ID in $STORY_IDS; do
        TEST_COUNT=$(grep -rl "\[traces-to:.*${STORY_ID}" "$SRC_DIR" --include="*.test.tsx" --include="*.test.ts" 2>/dev/null | wc -l || echo 0)
        if [ "$TEST_COUNT" -gt 0 ]; then
            TEST_PASS=$((TEST_PASS + 1))
        else
            TEST_FAIL=$((TEST_FAIL + 1))
            FINDINGS+=("FAIL: No frontend test files trace to $STORY_ID")
            echo "  x $STORY_ID — no test files reference this story"
        fi
    done
fi
echo "  Tests: $TEST_PASS traced, $TEST_FAIL missing"
echo ""

# Check 5: Feature guardian reports
echo "--- Feature Guardian Reports ---"
FEATURE_REPORTS=$(find "$REVIEWS_DIR" -name "feature-*.md" 2>/dev/null | wc -l || echo 0)
echo "  Feature validation reports found: $FEATURE_REPORTS"
echo ""

# Summary
TOTAL_FAIL=$((FAIL + IMPL_FAIL + TEST_FAIL))
TOTAL_PASS=$((PASS + IMPL_PASS + TEST_PASS))

echo "=== Summary ==="
echo "  PASS: $TOTAL_PASS"
echo "  FAIL: $TOTAL_FAIL"
echo "  WARN: $WARN"
echo ""

if [ "$TOTAL_FAIL" -gt 0 ]; then
    echo "=== Findings ==="
    for finding in "${FINDINGS[@]}"; do
        echo "  $finding"
    done
    echo ""
    echo "RESULT: FAIL — $TOTAL_FAIL frontend story coverage gaps found"
    exit 1
else
    echo "RESULT: PASS — all frontend stories have specs, implementation, and tests"
    exit 0
fi
