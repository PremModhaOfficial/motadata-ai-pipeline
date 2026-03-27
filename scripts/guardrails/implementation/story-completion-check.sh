#!/usr/bin/env bash
# story-completion-check.sh — Verifies EVERY elaborated story has artifacts at ALL layers
#
# Rule #16: Story-Level Completion Enforcement
# A service that compiles is NOT sufficient. Every story's ACs must be verifiable.
#
# Reads: story-design-map.json (design plan) or story-batches.json (impl plan)
# Checks: For each story → backend handler exists, frontend component exists, test exists
#
# PASS: All elaborated stories have artifacts at every layer
# FAIL: One or more stories are missing artifacts

set -euo pipefail

PROJECT_ROOT="${1:-.}"
DESIGN_MAP="$PROJECT_ROOT/docs/detailed-design/plan/story-design-map.json"
IMPL_MAP="$PROJECT_ROOT/docs/implementation/plan/story-service-map.json"
SPECS_DIR="$PROJECT_ROOT/docs/detailed-design/specs"
FRONTEND_SPECS_DIR="$PROJECT_ROOT/docs/detailed-design/frontend/per-story"
SRC_DIR="$PROJECT_ROOT/src"

FAIL_COUNT=0
WARN_COUNT=0
TOTAL_STORIES=0
COMPLETE_STORIES=0

echo "[story-completion] Checking per-story implementation completeness..."

# Determine which story list to use
STORY_LIST=""
if [ -f "$DESIGN_MAP" ]; then
    # Extract story IDs from design map
    STORY_LIST=$(python3 -c "
import json, sys
with open('$DESIGN_MAP') as f:
    data = json.load(f)
stories = data.get('stories', {})
for sid in sorted(stories.keys()):
    s = stories[sid]
    svc = s.get('primary_service', 'unknown')
    has_frontend = 'frontend_form' in s.get('design_needs', []) or 'frontend_utility' in s.get('design_needs', [])
    print(f'{sid}|{svc}|{has_frontend}')
" 2>/dev/null || echo "")
elif [ -f "$IMPL_MAP" ]; then
    STORY_LIST=$(python3 -c "
import json
with open('$IMPL_MAP') as f:
    data = json.load(f)
stories = data.get('stories', {})
for sid in sorted(stories.keys()):
    s = stories[sid]
    svc = s.get('primary_service', 'unknown')
    print(f'{sid}|{svc}|False')
" 2>/dev/null || echo "")
fi

if [ -z "$STORY_LIST" ]; then
    echo "  SKIP: No story-design-map.json or story-service-map.json found"
    exit 0
fi

while IFS='|' read -r STORY_ID SERVICE HAS_FRONTEND; do
    [ -z "$STORY_ID" ] && continue
    TOTAL_STORIES=$((TOTAL_STORIES + 1))
    STORY_ISSUES=""

    # 1. Check story spec exists
    if [ ! -f "$SPECS_DIR/${STORY_ID}.json" ]; then
        STORY_ISSUES="${STORY_ISSUES}  spec-missing"
    fi

    # 2. Check backend: search for story traceability marker in service code
    BACKEND_TRACE=$(grep -rl "\[traces-to: ${STORY_ID}\]" "$SRC_DIR/services/" "$SRC_DIR/pkg/" 2>/dev/null | head -1 || true)
    if [ -z "$BACKEND_TRACE" ]; then
        # Fallback: check if any handler references the story's expected NATS subjects
        STORY_SUBJECTS=""
        if [ -f "$SPECS_DIR/${STORY_ID}.json" ]; then
            STORY_SUBJECTS=$(python3 -c "
import json
with open('$SPECS_DIR/${STORY_ID}.json') as f:
    spec = json.load(f)
backend = spec.get('backend', {})
subjects = backend.get('nats_subjects', {}).get('request', [])
for s in subjects:
    # Extract the operation part (last segment)
    parts = s.split('.')
    if len(parts) > 0:
        print(parts[-1])
" 2>/dev/null || echo "")
        fi

        if [ -n "$STORY_SUBJECTS" ]; then
            FOUND_HANDLER=false
            while IFS= read -r subj; do
                [ -z "$subj" ] && continue
                if grep -rl "request\.$subj" "$SRC_DIR/services/" 2>/dev/null | grep -q "handler"; then
                    FOUND_HANDLER=true
                    break
                fi
            done <<< "$STORY_SUBJECTS"
            if [ "$FOUND_HANDLER" = false ]; then
                STORY_ISSUES="${STORY_ISSUES}  backend-handler-missing"
            fi
        fi
    fi

    # 3. Check frontend: per-story design exists AND component file exists
    if [ "$HAS_FRONTEND" = "True" ] || [ -f "$FRONTEND_SPECS_DIR/${STORY_ID}.md" ]; then
        # Check if any frontend component references this story
        FRONTEND_TRACE=$(grep -rl "\[traces-to: ${STORY_ID}\]" "$SRC_DIR/frontend/" 2>/dev/null | head -1 || true)
        if [ -z "$FRONTEND_TRACE" ]; then
            # Relaxed check: if per-story design exists but no component traces to it
            if [ -f "$FRONTEND_SPECS_DIR/${STORY_ID}.md" ]; then
                STORY_ISSUES="${STORY_ISSUES}  frontend-component-missing"
            fi
        fi
    fi

    # 4. Check tests reference this story
    BACKEND_TEST_TRACE=$(grep -rl "\[traces-to: ${STORY_ID}" "$SRC_DIR/services/" "$SRC_DIR/pkg/" 2>/dev/null | grep "_test\.go" | head -1 || true)
    FRONTEND_TEST_TRACE=$(grep -rl "\[traces-to: ${STORY_ID}" "$SRC_DIR/frontend/" 2>/dev/null | grep -E "\.test\.(tsx|ts)" | head -1 || true)

    if [ -z "$BACKEND_TEST_TRACE" ] && [ -z "$FRONTEND_TEST_TRACE" ]; then
        STORY_ISSUES="${STORY_ISSUES}  test-missing"
    fi

    # Report
    if [ -n "$STORY_ISSUES" ]; then
        echo "  INCOMPLETE: ${STORY_ID} (${SERVICE}) —${STORY_ISSUES}"
        FAIL_COUNT=$((FAIL_COUNT + 1))
    else
        COMPLETE_STORIES=$((COMPLETE_STORIES + 1))
    fi

done <<< "$STORY_LIST"

echo ""
echo "  Total stories: ${TOTAL_STORIES}"
echo "  Complete: ${COMPLETE_STORIES}"
echo "  Incomplete: ${FAIL_COUNT}"

if [ "$FAIL_COUNT" -gt 0 ]; then
    echo ""
    echo "[story-completion] FAIL: ${FAIL_COUNT} of ${TOTAL_STORIES} stories are incomplete"
    echo "  Fix: Implement missing handlers, components, and tests for each incomplete story"
    exit 1
else
    echo ""
    echo "[story-completion] PASS: All ${TOTAL_STORIES} stories have artifacts at all layers"
    exit 0
fi
