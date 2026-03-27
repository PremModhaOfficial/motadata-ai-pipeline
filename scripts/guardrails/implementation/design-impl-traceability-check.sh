#!/usr/bin/env bash
# design-impl-traceability-check.sh — Verifies implementation matches design specs
#
# Rule #16: Design-to-Implementation Traceability
# For each story spec, verify the implementation has the required artifacts.
#
# Reads: docs/detailed-design/specs/<story-id>.json
# Checks: NATS subjects registered, frontend components exist, domain models exist
#
# PASS: All design specs have matching implementation artifacts
# FAIL: Design specs exist without matching implementation

set -euo pipefail

PROJECT_ROOT="${1:-.}"
SPECS_DIR="$PROJECT_ROOT/docs/detailed-design/specs"
SRC_DIR="$PROJECT_ROOT/src"

FAIL_COUNT=0
CHECKED=0

echo "[design-impl-traceability] Verifying implementation matches design specs..."

if [ ! -d "$SPECS_DIR" ]; then
    echo "  SKIP: No design specs directory found"
    exit 0
fi

for SPEC_FILE in "$SPECS_DIR"/*.json; do
    [ ! -f "$SPEC_FILE" ] && continue
    STORY_ID=$(basename "$SPEC_FILE" .json)
    CHECKED=$((CHECKED + 1))
    ISSUES=""

    # Extract expected NATS subjects from spec
    EXPECTED_SUBJECTS=$(python3 -c "
import json, sys
try:
    with open('$SPEC_FILE') as f:
        spec = json.load(f)
    backend = spec.get('backend', {})
    subjects = backend.get('nats_subjects', {})
    for category in ['request', 'event']:
        for s in subjects.get(category, []):
            # Extract the last two segments (entity.operation)
            parts = s.replace('{tenant_id}', '*').replace('{id}', '*').split('.')
            if len(parts) >= 2:
                print('.'.join(parts[-2:]))
    # Also check domain_operations
    for op in backend.get('domain_operations', []):
        if isinstance(op, dict) and 'name' in op:
            print('op:' + op['name'])
        elif isinstance(op, str):
            print('op:' + op)
except Exception as e:
    pass
" 2>/dev/null || echo "")

    if [ -n "$EXPECTED_SUBJECTS" ]; then
        while IFS= read -r item; do
            [ -z "$item" ] && continue
            if [[ "$item" == op:* ]]; then
                # Check domain operation exists as a method
                OP_NAME="${item#op:}"
                # Search for the method in service code (case-insensitive first char for Go export)
                FIRST_CHAR=$(echo "${OP_NAME:0:1}" | tr '[:lower:]' '[:upper:]')
                REST="${OP_NAME:1}"
                METHOD_FOUND=$(grep -rl "func.*${FIRST_CHAR}${REST}" "$SRC_DIR/services/" 2>/dev/null | head -1 || true)
                if [ -z "$METHOD_FOUND" ]; then
                    ISSUES="${ISSUES}\n    - Domain operation '${OP_NAME}' not found in any service"
                fi
            else
                # Check NATS subject handler exists
                SUBJECT_PATTERN=$(echo "$item" | sed 's/\./\\./g')
                HANDLER_FOUND=$(grep -rl "$SUBJECT_PATTERN" "$SRC_DIR/services/" 2>/dev/null | grep -E "handler|main" | head -1 || true)
                if [ -z "$HANDLER_FOUND" ]; then
                    ISSUES="${ISSUES}\n    - NATS subject '${item}' has no registered handler"
                fi
            fi
        done <<< "$EXPECTED_SUBJECTS"
    fi

    # Check frontend component expectations from per-story design
    FRONTEND_DESIGN="$PROJECT_ROOT/docs/detailed-design/frontend/per-story/${STORY_ID}.md"
    if [ -f "$FRONTEND_DESIGN" ]; then
        # Extract expected component names from the design
        EXPECTED_COMPONENTS=$(grep -oE '[A-Z][a-zA-Z]+Page|[A-Z][a-zA-Z]+Form|[A-Z][a-zA-Z]+Dialog|[A-Z][a-zA-Z]+Picker|[A-Z][a-zA-Z]+Uploader' "$FRONTEND_DESIGN" 2>/dev/null | sort -u | head -10 || true)
        if [ -n "$EXPECTED_COMPONENTS" ]; then
            while IFS= read -r comp; do
                [ -z "$comp" ] && continue
                # Search for component export in frontend source
                COMP_FOUND=$(grep -rl "export.*$comp\|const $comp\|function $comp" "$SRC_DIR/frontend/" 2>/dev/null | head -1 || true)
                if [ -z "$COMP_FOUND" ]; then
                    ISSUES="${ISSUES}\n    - Frontend component '${comp}' from per-story design not found"
                fi
            done <<< "$EXPECTED_COMPONENTS"
        fi
    fi

    if [ -n "$ISSUES" ]; then
        echo "  FAIL: ${STORY_ID} — design spec has unimplemented artifacts:"
        echo -e "$ISSUES"
        FAIL_COUNT=$((FAIL_COUNT + 1))
    fi

done

echo ""
echo "  Checked: ${CHECKED} story specs"
echo "  Failed: ${FAIL_COUNT}"

if [ "$FAIL_COUNT" -gt 0 ]; then
    echo ""
    echo "[design-impl-traceability] FAIL: ${FAIL_COUNT} stories have design specs without matching implementation"
    exit 1
else
    echo ""
    echo "[design-impl-traceability] PASS: All design specs have matching implementation artifacts"
    exit 0
fi
