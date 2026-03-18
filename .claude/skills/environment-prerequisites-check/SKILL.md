---
name: environment-prerequisites-check
description: >
  Guides phase leads to verify runtime tool availability at phase start.
  Covers Go compiler, Node.js/npm, gcc, golangci-lint, gosec, and
  phase-specific tools. Provides a checklist, impact matrix, and
  remediation guidance for missing tools.
  Keywords: environment, prerequisites, runtime, Go, Node.js, gcc,
  golangci-lint, guardrail, phase start, verification.
---

# Environment Prerequisites Check

Phase leads MUST verify runtime tool availability before launching agent
waves. Missing runtimes cause cascading guardrail failures that produce
zero quality signal.

## When to Use
- At the START of any phase (before Wave 1)
- When guardrails report SKIP or FAIL due to missing tools
- Used by: implementation-lead, testing-lead, frontend-lead, detailed-design-lead

## Origin
Feedback run-2: Missing runtimes caused cascading guardrail failures across
4 phases — Go runtime missing in implementation/testing, Node.js missing in
frontend (11 guardrails skipped, 100% skip rate), gcc missing in implementation.

## Go Phase Prerequisites

| Tool | Required By | Check Command | Install |
|------|------------|---------------|---------|
| `go` (1.26+) | All Go phases | `go version` | Download from golang.org |
| `gcc` | CGO-enabled builds, race detector | `gcc --version` | `apt install build-essential` |
| `golangci-lint` | lint-check guardrail | `golangci-lint --version` | `go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest` |
| `gosec` | security-scan guardrail | `gosec --version` | `go install github.com/securego/gosec/v2/cmd/gosec@latest` |
| `go-mutesting` | mutation-score-gate | `go-mutesting --version` | `go install github.com/zimmski/go-mutesting/cmd/go-mutesting@latest` |
| `migrate` | migration-check guardrail | `migrate --version` | `go install -tags 'postgres' github.com/golang-migrate/migrate/v4/cmd/migrate@latest` |

## Frontend Phase Prerequisites

| Tool | Required By | Check Command | Install |
|------|------------|---------------|---------|
| `node` (20+) | All frontend phases | `node --version` | Download from nodejs.org |
| `npm` (9+) | Dependency management | `npm --version` | Bundled with Node.js |
| `tsc` | tsc-check guardrail | `npx tsc --version` | `npm install typescript` |
| `vitest` | vitest-check, coverage-gate | `npx vitest --version` | `npm install vitest` |
| `playwright` | E2E tests | `npx playwright --version` | `npx playwright install` |

## Verification Script Template

```bash
#!/bin/bash
# Phase prerequisites check — run before Wave 1
set -e
PHASE=$1
MISSING=()

check_tool() {
  if ! command -v "$1" &>/dev/null; then
    MISSING+=("$1")
    echo "FAIL: $1 not found (required for: $2)"
  else
    echo "PASS: $1 ($($1 --version 2>/dev/null | head -1))"
  fi
}

case "$PHASE" in
  implementation|testing)
    check_tool go "compilation, tests"
    check_tool gcc "race detector, CGO"
    check_tool golangci-lint "lint guardrail"
    ;;
  frontend)
    check_tool node "build, tests"
    check_tool npm "dependencies"
    ;;
esac

if [ ${#MISSING[@]} -gt 0 ]; then
  echo "BLOCKER: ${#MISSING[@]} tools missing. Guardrails will produce zero quality signal."
  exit 1
fi
echo "All prerequisites satisfied."
```

## Missing Tool Impact Matrix

| Missing Tool | Guardrails Affected | Impact |
|-------------|-------------------|--------|
| `go` | compile-check, test-check, coverage-check, lint-check, all Go guardrails | 100% guardrail skip |
| `gcc` | race detector, CGO builds | Security: race conditions undetected |
| `golangci-lint` | lint-check | Code quality unverified |
| `node` | All frontend guardrails (11 total) | 100% frontend quality gate skip |
| `gosec` | security-scan | OWASP vulnerabilities undetected |

## Phase Lead Protocol

1. Run prerequisites check script at phase start
2. If tools are missing:
   a. Log a `"type":"event"` decision entry with severity "high" listing missing tools
   b. Estimate scope impact (how many guardrails will be affected)
   c. Decide: proceed with degraded quality gates OR block until tools are available
   d. If proceeding, log the decision with explicit risk acceptance
3. Include prerequisites status in the phase report
