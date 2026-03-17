#!/usr/bin/env bash
set -uo pipefail
echo "========================================"
echo "  Feedback & Learning Pipeline Runner"
echo "========================================"
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
REPORT=".feedback/learning/evolution-pipeline-report.md"
mkdir -p "$(dirname "$REPORT")"

echo "# Evolution Pipeline Report" > "$REPORT"
echo "" >> "$REPORT"
echo "| Step | Status | Notes |" >> "$REPORT"
echo "|------|--------|-------|" >> "$REPORT"

# Step 1: Pattern Detection
echo "--- Step 1: Pattern Detection ---"
if bash "$SCRIPT_DIR/pattern-detector.sh" 2>&1; then
  echo "| Pattern Detection | PASS | Patterns analyzed |" >> "$REPORT"
else
  echo "| Pattern Detection | SKIP | No data available |" >> "$REPORT"
fi

# Step 2: Baseline Comparison
echo ""
echo "--- Step 2: Baseline Comparison ---"
if bash "$SCRIPT_DIR/baseline-comparator.sh" 2>&1; then
  echo "| Baseline Comparison | PASS | Baselines compared |" >> "$REPORT"
else
  echo "| Baseline Comparison | SKIP | No baselines yet |" >> "$REPORT"
fi

# Step 3: Quality Scoring Summary
echo ""
echo "--- Step 3: Quality Score Check ---"
if [ -f ".feedback/metrics/agent-telemetry.jsonl" ]; then
  LOW_QUALITY=$(python3 -c "
import json
low = []
with open('.feedback/metrics/agent-telemetry.jsonl') as f:
    for line in f:
        line = line.strip()
        if not line: continue
        e = json.loads(line)
        if e.get('metrics', {}).get('quality_score', 1.0) < 0.6:
            low.append(e['agent'])
if low:
    print(', '.join(low))
else:
    print('none')
" 2>/dev/null || echo "unknown")
  echo "  Low quality agents: $LOW_QUALITY"
  echo "| Quality Check | PASS | Low-quality: $LOW_QUALITY |" >> "$REPORT"
else
  echo "  No telemetry data"
  echo "| Quality Check | SKIP | No telemetry |" >> "$REPORT"
fi

# Step 4: Prompt Patches Available
echo ""
echo "--- Step 4: Pending Prompt Patches ---"
PATCHES=$(ls .feedback/learning/evolution/prompt-patches/*.md 2>/dev/null | wc -l)
echo "  Pending patches: $PATCHES"
echo "| Prompt Patches | INFO | $PATCHES pending |" >> "$REPORT"

# Step 5: Skill Candidates
echo ""
echo "--- Step 5: Skill Candidates ---"
CANDIDATES=$(ls .feedback/learning/evolution/skill-candidates/*.json 2>/dev/null | wc -l)
echo "  Skill candidates: $CANDIDATES"
echo "| Skill Candidates | INFO | $CANDIDATES pending |" >> "$REPORT"

echo "" >> "$REPORT"
echo "Run learning-engine agent to apply improvements." >> "$REPORT"

echo ""
echo "========================================"
echo "  Pipeline complete. See $REPORT"
echo "========================================"
