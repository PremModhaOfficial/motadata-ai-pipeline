#!/bin/bash
# go-version-check.sh — Enforces Go 1.26 across all project artifacts.
# Runs as a guardrail in implementation, testing, and deployment phases.
#
# Checks: go.mod, Dockerfile.services, CI pipeline, local Go runtime.
# EXIT 1 on any version mismatch.

set -uo pipefail

REQUIRED_GO_VERSION="1.26"
EXIT_CODE=0
CHECKS_PASSED=0
CHECKS_FAILED=0

echo "==> Go Version Enforcement Check (required: Go $REQUIRED_GO_VERSION)"
echo ""

# 1. Check go.mod
GOMOD_VERSION=$(grep '^go ' src/go.mod 2>/dev/null | awk '{print $2}')
if [ "$GOMOD_VERSION" = "$REQUIRED_GO_VERSION" ]; then
    echo "  PASS: go.mod declares go $GOMOD_VERSION"
    CHECKS_PASSED=$((CHECKS_PASSED + 1))
else
    echo "  FAIL: go.mod declares go $GOMOD_VERSION (expected $REQUIRED_GO_VERSION)"
    CHECKS_FAILED=$((CHECKS_FAILED + 1))
    EXIT_CODE=1
fi

# 2. Check Dockerfile.services
DOCKERFILE_VERSION=$(grep 'ARG GO_VERSION=' Dockerfile.services 2>/dev/null | head -1 | sed 's/ARG GO_VERSION=//')
if [ "$DOCKERFILE_VERSION" = "$REQUIRED_GO_VERSION" ]; then
    echo "  PASS: Dockerfile.services uses GO_VERSION=$DOCKERFILE_VERSION"
    CHECKS_PASSED=$((CHECKS_PASSED + 1))
else
    echo "  FAIL: Dockerfile.services uses GO_VERSION=$DOCKERFILE_VERSION (expected $REQUIRED_GO_VERSION)"
    CHECKS_FAILED=$((CHECKS_FAILED + 1))
    EXIT_CODE=1
fi

# 3. Check CI pipeline
if [ -f .github/workflows/ci.yml ]; then
    CI_VERSION=$(grep 'GO_VERSION:' .github/workflows/ci.yml 2>/dev/null | head -1 | sed 's/.*GO_VERSION: *"\(.*\)"/\1/' | sed 's/.x$//')
    if [ "$CI_VERSION" = "$REQUIRED_GO_VERSION" ]; then
        echo "  PASS: CI pipeline uses GO_VERSION=$CI_VERSION.x"
        CHECKS_PASSED=$((CHECKS_PASSED + 1))
    else
        echo "  FAIL: CI pipeline uses GO_VERSION=$CI_VERSION (expected $REQUIRED_GO_VERSION)"
        CHECKS_FAILED=$((CHECKS_FAILED + 1))
        EXIT_CODE=1
    fi
else
    echo "  SKIP: No CI pipeline found"
fi

# 4. Check local Go runtime (if available)
if command -v go &>/dev/null; then
    LOCAL_VERSION=$(go version 2>/dev/null | awk '{print $3}' | sed 's/go//')
    LOCAL_MAJOR_MINOR=$(echo "$LOCAL_VERSION" | grep -oP '^\d+\.\d+')
    if [ "$LOCAL_MAJOR_MINOR" = "$REQUIRED_GO_VERSION" ]; then
        echo "  PASS: Local Go runtime is $LOCAL_VERSION"
        CHECKS_PASSED=$((CHECKS_PASSED + 1))
    else
        echo "  WARN: Local Go runtime is $LOCAL_VERSION (project requires $REQUIRED_GO_VERSION)"
        echo "        Docker builds will use the correct version regardless."
    fi
else
    echo "  INFO: No local Go runtime found (Docker builds use golang:$REQUIRED_GO_VERSION-alpine)"
fi

# 5. Check for stale version references in skills/agents
STALE_REFS=$(grep -rl 'Go 1\.2[0-5]\|golang:1\.2[0-5]\|go 1\.2[0-5]' .claude/skills/ .claude/agents/ 2>/dev/null | grep -v vendor/ | wc -l)
if [ "$STALE_REFS" -gt 0 ]; then
    echo "  WARN: $STALE_REFS files in .claude/ still reference Go versions older than $REQUIRED_GO_VERSION"
    grep -rl 'Go 1\.2[0-5]\|golang:1\.2[0-5]\|go 1\.2[0-5]' .claude/skills/ .claude/agents/ 2>/dev/null | grep -v vendor/ | head -5 | sed 's/^/        /'
    if [ "$STALE_REFS" -gt 5 ]; then
        echo "        ... and $((STALE_REFS - 5)) more"
    fi
fi

echo ""
echo "Checks passed: $CHECKS_PASSED | Checks failed: $CHECKS_FAILED"

if [ $EXIT_CODE -ne 0 ]; then
    echo "FAIL: Go version mismatch detected. All artifacts must use Go $REQUIRED_GO_VERSION."
else
    echo "PASS: All critical artifacts use Go $REQUIRED_GO_VERSION."
fi

exit $EXIT_CODE
