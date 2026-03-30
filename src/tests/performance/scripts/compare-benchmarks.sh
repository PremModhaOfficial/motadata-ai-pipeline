#!/usr/bin/env bash
# compare-benchmarks.sh — Compare baseline vs current benchmark results using benchstat.
#
# Usage:
#   ./compare-benchmarks.sh [reports_dir]
#
# Acceptable regression thresholds:
#   Hot paths (compiler, cache, schema):  < 5%  slowdown
#   MsgPack encode/decode:               < 10% slowdown
#   Overall:                             < 10% slowdown
#
# Prerequisites:
#   go install golang.org/x/perf/cmd/benchstat@latest

set -euo pipefail

REPORTS_DIR="${1:-src/tests/performance/reports}"
BASELINE="${REPORTS_DIR}/baseline.txt"
CURRENT="${REPORTS_DIR}/current.txt"

if [[ ! -f "${BASELINE}" ]]; then
  echo "ERROR: baseline.txt not found at ${BASELINE}"
  echo "Run: ./run-benchmarks.sh baseline"
  exit 1
fi

if [[ ! -f "${CURRENT}" ]]; then
  echo "ERROR: current.txt not found at ${CURRENT}"
  echo "Run: ./run-benchmarks.sh current"
  exit 1
fi

if ! command -v benchstat &>/dev/null; then
  echo "benchstat not found. Installing..."
  go install golang.org/x/perf/cmd/benchstat@latest
fi

echo "============================================================"
echo "Benchmark Comparison: baseline vs current"
echo "Regression thresholds:"
echo "  Hot paths (compiler, cache, schema derivation): < 5%"
echo "  MsgPack encode/decode:                         < 10%"
echo "============================================================"
echo ""

benchstat "${BASELINE}" "${CURRENT}"

echo ""
echo "Legend:"
echo "  ~    : no significant change"
echo "  +X%  : REGRESSION (current is slower)"
echo "  -X%  : improvement (current is faster)"
echo ""
echo "Any +% on hot-path benchmarks (DALCompiler, L1CacheGet, TenantSchemaDerivation)"
echo "exceeding 5% should be investigated before merging."
