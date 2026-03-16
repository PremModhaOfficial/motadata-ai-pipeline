#!/usr/bin/env bash
set -euo pipefail
echo "=== Tenant Isolation Gate ==="
cd "$(git rev-parse --show-toplevel)/src" 2>/dev/null || cd src 2>/dev/null || { echo "SKIP: src/ directory not found"; exit 0; }
echo "Running tenant isolation tests..."
ISOLATION_TESTS=$(grep -rl 'TestTenantIsolation\|tenant_isolation' . --include='*_test.go' 2>/dev/null)
if [ -z "$ISOLATION_TESTS" ]; then echo "WARN: No tenant isolation tests found"; exit 0; fi
go test -tags=tenant_isolation -run='TestTenantIsolation' -race -count=1 ./... 2>&1
EXIT_CODE=$?
if [ $EXIT_CODE -eq 0 ]; then echo "PASS: Tenant isolation verified"; else echo "FAIL: Tenant isolation tests failed — CRITICAL"; fi
exit $EXIT_CODE
