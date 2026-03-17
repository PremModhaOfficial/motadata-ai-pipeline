#!/usr/bin/env bash
# Dev-mode readiness check — ensures services can run locally without external infra
set -euo pipefail

ROOT_DIR="$(dirname "$0")/../../.."
SRC_DIR="$ROOT_DIR/src"
echo "=== Dev-Mode Readiness Check ==="

RESULT=0
WARNINGS=0

# Check 1: docker-compose.yml exists
if [[ ! -f "$ROOT_DIR/docker-compose.yml" ]]; then
    echo "FAIL: docker-compose.yml not found"
    echo "  No way to run the system locally"
    RESULT=1
else
    echo "PASS: docker-compose.yml exists"

    # Check 1b: Services defined in docker-compose
    SERVICE_COUNT=$(grep -cP '^\s{2}\w.*:$' "$ROOT_DIR/docker-compose.yml" 2>/dev/null || echo "0")
    echo "  Services defined: $SERVICE_COUNT"
fi

# Check 2: No hard Cognito dependency (AUTH_MODE or dev bypass exists)
echo ""
echo "--- Auth Dev-Mode Check ---"
COGNITO_REQUIRED=$(grep -rl 'COGNITO_ISSUER_URL.*required\|CognitoIssuerURL.*required\|"COGNITO_ISSUER_URL is required"' \
    "$SRC_DIR" --include="*.go" 2>/dev/null || true)

if [[ -n "$COGNITO_REQUIRED" ]]; then
    # Check if there's a dev-mode bypass
    AUTH_MODE_CHECK=$(grep -rl 'AUTH_MODE\|AuthMode\|auth.*mode.*dev' "$SRC_DIR" --include="*.go" 2>/dev/null || true)
    if [[ -z "$AUTH_MODE_CHECK" ]]; then
        echo "FAIL: Cognito is required with no dev-mode bypass"
        echo "  Files requiring Cognito:"
        echo "$COGNITO_REQUIRED" | head -5 | sed 's/^/    /'
        echo "  Fix: Add AUTH_MODE env var with dev/production modes"
        RESULT=1
    else
        echo "PASS: Auth has dev-mode bypass (AUTH_MODE found)"
    fi
else
    echo "PASS: No hard Cognito requirement detected"
fi

# Check 3: Encryption keys have dev defaults
echo ""
echo "--- Encryption Key Check ---"
ENCRYPTION_REQUIRED=$(grep -rl 'ENCRYPTION_KEY.*required\|"ENCRYPTION_KEY.*is required"' \
    "$SRC_DIR" --include="*.go" 2>/dev/null || true)

if [[ -n "$ENCRYPTION_REQUIRED" ]]; then
    # Check docker-compose for dev key
    if [[ -f "$ROOT_DIR/docker-compose.yml" ]]; then
        if grep -q 'ENCRYPTION_KEY' "$ROOT_DIR/docker-compose.yml" 2>/dev/null; then
            echo "PASS: ENCRYPTION_KEY provided in docker-compose.yml"
        else
            echo "FAIL: ENCRYPTION_KEY required but not in docker-compose.yml"
            RESULT=1
        fi
    else
        echo "FAIL: ENCRYPTION_KEY required but no docker-compose.yml to provide it"
        RESULT=1
    fi
else
    echo "PASS: No hard encryption key requirement"
fi

# Check 4: NATS stream provisioning exists
echo ""
echo "--- NATS Provisioning Check ---"
NATS_SEED=$(find "$ROOT_DIR/scripts" -name "*nats*seed*" -o -name "*nats*init*" 2>/dev/null | head -1)
if [[ -n "$NATS_SEED" ]]; then
    echo "PASS: NATS seed script found at $NATS_SEED"
else
    # Check docker-compose for nats-seed service
    if [[ -f "$ROOT_DIR/docker-compose.yml" ]] && grep -q 'nats-seed\|nats.*init' "$ROOT_DIR/docker-compose.yml" 2>/dev/null; then
        echo "PASS: NATS seed container defined in docker-compose.yml"
    else
        echo "WARN: No NATS stream provisioning found"
        echo "  Services may crash with 'stream not found' errors"
        WARNINGS=$((WARNINGS + 1))
    fi
fi

# Check 5: Each service has env vars in docker-compose
echo ""
echo "--- Service Environment Check ---"
if [[ -f "$ROOT_DIR/docker-compose.yml" ]]; then
    for SERVICE_DIR in "$SRC_DIR"/services/*/; do
        [[ -d "$SERVICE_DIR" ]] || continue
        SERVICE_NAME=$(basename "$SERVICE_DIR")
        # Normalize service name (replace _ with -)
        if grep -q "$SERVICE_NAME" "$ROOT_DIR/docker-compose.yml" 2>/dev/null; then
            echo "  PASS: $SERVICE_NAME defined in docker-compose"
        else
            echo "  WARN: $SERVICE_NAME not found in docker-compose.yml"
            WARNINGS=$((WARNINGS + 1))
        fi
    done
fi

# Summary
echo ""
if [[ $RESULT -ne 0 ]]; then
    echo "FAIL: Dev-mode readiness issues found"
    exit 1
fi

if [[ $WARNINGS -gt 0 ]]; then
    echo "PASS (with $WARNINGS warnings): System can likely run locally but may have issues"
    exit 0
fi

echo "PASS: System is ready for local development"
exit 0
