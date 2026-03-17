#!/usr/bin/env bash
# Docker build context validation — ensures Dockerfiles align with go.mod location
set -euo pipefail

ROOT_DIR="$(dirname "$0")/../../.."
SRC_DIR="$ROOT_DIR/src"
echo "=== Docker Build Context Check ==="

RESULT=0

# Check 1: Verify go.mod location
if [[ ! -f "$SRC_DIR/go.mod" ]]; then
    echo "FAIL: go.mod not found at src/go.mod"
    exit 1
fi

MODULE_PATH=$(grep '^module ' "$SRC_DIR/go.mod" | awk '{print $2}')
echo "Module path: $MODULE_PATH (at src/go.mod)"

# Check 2: If Dockerfile.services exists (unified approach), validate it
if [[ -f "$ROOT_DIR/Dockerfile.services" ]]; then
    echo "Found: Dockerfile.services (unified)"

    # Check that it doesn't reference src/ in build paths
    if grep -qP 'go build.*\./src/' "$ROOT_DIR/Dockerfile.services" 2>/dev/null; then
        echo "FAIL: Dockerfile.services references ./src/ in go build path"
        echo "  Build context should be ./src, so paths should be ./services/... not ./src/services/..."
        RESULT=1
    fi

    # Check that COPY go.mod doesn't include a src/ prefix
    if grep -qP 'COPY\s+src/go\.mod' "$ROOT_DIR/Dockerfile.services" 2>/dev/null; then
        echo "FAIL: Dockerfile.services copies src/go.mod — build context should already be src/"
        RESULT=1
    fi
fi

# Check 3: Per-service Dockerfiles
for DOCKERFILE in "$SRC_DIR"/services/*/Dockerfile; do
    [[ -f "$DOCKERFILE" ]] || continue
    SERVICE_DIR=$(dirname "$DOCKERFILE")
    SERVICE_NAME=$(basename "$SERVICE_DIR")
    echo "Checking: $SERVICE_NAME/Dockerfile"

    # Check for go build paths that include src/
    if grep -qP 'go build.*\./src/' "$DOCKERFILE" 2>/dev/null; then
        echo "  FAIL: References ./src/ in go build — path should be relative to module root"
        RESULT=1
    fi

    # Check for COPY go.mod that won't resolve correctly
    # If Dockerfile is in src/services/X/ and does COPY go.mod, it needs ../../go.mod
    # or the build context must be set to src/
    if grep -qP 'COPY\s+go\.mod\s+go\.sum' "$DOCKERFILE" 2>/dev/null; then
        # This only works if build context is src/ (module root)
        # Check if docker-compose.yml sets the right context
        if [[ -f "$ROOT_DIR/docker-compose.yml" ]]; then
            if ! grep -qP "context:.*src" "$ROOT_DIR/docker-compose.yml" 2>/dev/null; then
                echo "  WARN: COPY go.mod assumes build context is module root (src/)"
                echo "  Verify docker-compose.yml sets 'context: ./src' for $SERVICE_NAME"
            fi
        fi
    fi
done

# Check 4: docker-compose.yml build contexts
if [[ -f "$ROOT_DIR/docker-compose.yml" ]]; then
    echo "Checking: docker-compose.yml build contexts"

    # Extract build context paths and verify they point to module root
    if grep -qP 'context:' "$ROOT_DIR/docker-compose.yml" 2>/dev/null; then
        CONTEXTS=$(grep -P 'context:' "$ROOT_DIR/docker-compose.yml" | sed 's/.*context:\s*//' | sort -u)
        while IFS= read -r CTX; do
            CTX_TRIMMED=$(echo "$CTX" | tr -d '[:space:]' | tr -d '"' | tr -d "'")
            if [[ "$CTX_TRIMMED" == "." ]] || [[ "$CTX_TRIMMED" == "./" ]]; then
                echo "  WARN: Build context is repo root (.) — go.mod is in src/, not repo root"
                echo "  Consider using 'context: ./src' instead"
            fi
        done <<< "$CONTEXTS"
    fi
else
    echo "WARN: No docker-compose.yml found"
fi

if [[ $RESULT -ne 0 ]]; then
    echo ""
    echo "FAIL: Docker build context issues detected"
    exit 1
fi

echo "PASS: Docker build contexts align with go.mod location"
exit 0
