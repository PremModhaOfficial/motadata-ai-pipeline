#!/usr/bin/env bash
# contract-handler-coverage-check.sh — Verifies every NATS contract has a registered handler
#
# Rule #16: Contract-Handler Coverage
# Catches the "missing handler" false negative — a handler never written is invisible
# to the ErrNotImplemented check. This script checks for MISSING handlers, not STUB handlers.
#
# Reads: cross-service-contracts.json OR routes.go subjects
# Checks: Every expected NATS subject has a QueueSubscribe registration in service code
#
# PASS: All contracts have handlers
# FAIL: Contracts exist without handlers

set -euo pipefail

PROJECT_ROOT="${1:-.}"
CONTRACTS_FILE="$PROJECT_ROOT/docs/implementation/plan/cross-service-contracts.json"
ROUTES_FILE="$PROJECT_ROOT/src/gateway/internal/adapters/http/routes.go"
SRC_DIR="$PROJECT_ROOT/src"

FAIL_COUNT=0
CHECKED=0

echo "[contract-handler-coverage] Checking NATS subject coverage..."

# Method 1: Check cross-service contracts
if [ -f "$CONTRACTS_FILE" ]; then
    echo "  Source: cross-service-contracts.json"
    EXPECTED_SUBJECTS=$(python3 -c "
import json
with open('$CONTRACTS_FILE') as f:
    data = json.load(f)
# Extract all NATS subjects from contracts
for contract in data.get('rpc_contracts', []):
    subj = contract.get('subject', '')
    if subj:
        # Normalize: replace tenant ID placeholder with *
        subj = subj.replace('{tenant_id}', '*').replace('{id}', '*')
        svc = contract.get('target_service', 'unknown')
        print(f'{subj}|{svc}')
for contract in data.get('event_contracts', []):
    subj = contract.get('subject', '')
    if subj:
        subj = subj.replace('{tenant_id}', '*').replace('{id}', '*')
        svc = contract.get('publisher', 'unknown')
        print(f'{subj}|{svc}')
" 2>/dev/null || echo "")
fi

# Method 2: Also check routes.go for gateway→service subjects
if [ -f "$ROUTES_FILE" ]; then
    echo "  Source: routes.go"
    ROUTE_SUBJECTS=$(grep -oP 'SubjectTemplate:\s*"[^"]*"' "$ROUTES_FILE" | sed 's/SubjectTemplate: *"//;s/"//' | while read -r subj; do
        # Normalize template variables
        NORM=$(echo "$subj" | sed 's/{[^}]*}/*/g')
        # Extract service from TargetService in same line
        echo "$NORM|gateway-route"
    done)
    if [ -n "$ROUTE_SUBJECTS" ]; then
        EXPECTED_SUBJECTS="${EXPECTED_SUBJECTS}
${ROUTE_SUBJECTS}"
    fi
fi

if [ -z "$EXPECTED_SUBJECTS" ]; then
    echo "  SKIP: No contracts or routes found"
    exit 0
fi

# Collect all registered NATS subscription subjects from service code
echo "  Collecting registered handlers..."
ALL_HANDLERS=$(grep -rn 'Subscribe\|QueueSubscribe' "$SRC_DIR/services/" "$SRC_DIR/gateway/" 2>/dev/null | grep -oP '"[^"]*request\.[^"]*"|"[^"]*event\.[^"]*"' | tr -d '"' | sort -u || true)

# Check each expected subject has a handler
SEEN_SUBJECTS=""
while IFS='|' read -r SUBJECT SOURCE; do
    [ -z "$SUBJECT" ] && continue

    # Deduplicate
    if echo "$SEEN_SUBJECTS" | grep -qF "$SUBJECT"; then
        continue
    fi
    SEEN_SUBJECTS="${SEEN_SUBJECTS}${SUBJECT}\n"

    CHECKED=$((CHECKED + 1))

    # Extract the unique part of the subject (after tenant.*)
    # e.g., tenant.*.identity.session.request.authenticate → identity.session.request.authenticate
    MATCH_PATTERN=$(echo "$SUBJECT" | sed 's/^tenant\.\*\.//; s/^platform\.//; s/\./\\./g; s/\*/[^.]*/g')

    FOUND=$(echo "$ALL_HANDLERS" | grep -E "$MATCH_PATTERN" || true)
    if [ -z "$FOUND" ]; then
        echo "  FAIL: No handler for subject: $SUBJECT"
        FAIL_COUNT=$((FAIL_COUNT + 1))
    fi
done <<< "$EXPECTED_SUBJECTS"

echo ""
echo "  Checked: ${CHECKED} subjects"
echo "  Missing handlers: ${FAIL_COUNT}"

if [ "$FAIL_COUNT" -gt 0 ]; then
    echo ""
    echo "[contract-handler-coverage] FAIL: ${FAIL_COUNT} NATS subjects have no registered handler"
    echo "  Fix: Add QueueSubscribe registrations for the missing subjects in the target service"
    exit 1
else
    echo ""
    echo "[contract-handler-coverage] PASS: All ${CHECKED} NATS subjects have registered handlers"
    exit 0
fi
