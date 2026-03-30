#!/usr/bin/env bash
# run-benchmarks.sh — Run all Go benchmarks and save results for comparison.
#
# Usage:
#   ./run-benchmarks.sh [baseline|current] [output_dir]
#
# Examples:
#   ./run-benchmarks.sh baseline ./reports
#   ./run-benchmarks.sh current  ./reports
#
# Output files:
#   {output_dir}/baseline.txt  — saved when first argument is "baseline"
#   {output_dir}/current.txt   — saved when first argument is "current"
#
# Prerequisites:
#   - Go 1.26+ in PATH
#   - Run from repository root (motadata-ai-pipeline/)

set -euo pipefail

LABEL="${1:-current}"
OUTPUT_DIR="${2:-src/tests/performance/reports}"
REPO_ROOT="$(cd "$(dirname "$0")/../../../.." && pwd)"
SRC_DIR="${REPO_ROOT}/src"

mkdir -p "${OUTPUT_DIR}"

OUTPUT_FILE="${OUTPUT_DIR}/${LABEL}.txt"

echo "Running Go benchmarks (label=${LABEL})..."
echo "Output: ${OUTPUT_FILE}"

# Run benchmarks with count=10 for statistical stability
# -benchmem enables memory allocation reporting
# -benchtime=100ms minimum per benchmark (faster CI runs)
cd "${SRC_DIR}"

{
  echo "# Benchmark run: ${LABEL}"
  echo "# Date: $(date -u +%Y-%m-%dT%H:%M:%SZ)"
  echo "# Go version: $(go version)"
  echo ""

  go test \
    -bench=. \
    -benchmem \
    -count=10 \
    -benchtime=100ms \
    -tags=benchmark \
    ./tests/performance/ 2>&1

  echo ""
  go test \
    -bench=. \
    -benchmem \
    -count=10 \
    -benchtime=100ms \
    -tags=benchmark \
    ./services/data-access-layer/internal/compiler/ 2>&1

} | tee "${OUTPUT_FILE}"

echo ""
echo "Benchmark results saved to: ${OUTPUT_FILE}"
echo "Run compare-benchmarks.sh to compare baseline vs current."
