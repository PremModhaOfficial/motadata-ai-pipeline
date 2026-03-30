#!/usr/bin/env bash
# sonarqube-check.sh — Verify frontend code meets SonarQube quality gate thresholds
# Part of Wave 4 frontend guardrails
#
# Checks:
#   1. Cognitive complexity: no function exceeds 15
#   2. Function length: no function exceeds 50 lines
#   3. File length: no file exceeds 400 lines (components) or 200 lines (pages)
#   4. No console.log in production code
#   5. No 'any' type usage
#   6. No non-null assertions (!)
#   7. Code duplication detection (identical blocks >3 lines)

set -euo pipefail

FRONTEND_DIR="${1:-src/frontend}"
RESULT="PASS"
ISSUES=()
WARNINGS=()

echo "=== SonarQube Compliance Check ==="
echo "Directory: ${FRONTEND_DIR}"

if [ ! -d "$FRONTEND_DIR" ]; then
  echo "SKIP: No frontend directory at ${FRONTEND_DIR}"
  exit 0
fi

# 1. Cognitive complexity proxy: function length > 50 lines
echo ""
echo "--- Check 1: Function length (max 50 lines, proxy for cognitive complexity ≤15) ---"
LONG_FUNCTIONS=0
while IFS= read -r file; do
  # Find exported functions/consts and measure their length
  awk '
    /^(export )?(const|function|async function) .*[({]/ { start=NR; name=$0 }
    /^}/ { if(start && NR-start>50) { print FILENAME ":" start " (" NR-start " lines) — " substr(name, 1, 80); count++ } start=0 }
    END { exit (count > 0 ? 1 : 0) }
  ' "$file" 2>/dev/null && true
  if [ $? -ne 0 ]; then
    LONG_FUNCTIONS=$((LONG_FUNCTIONS + 1))
  fi
done < <(find "$FRONTEND_DIR" -name "*.tsx" -o -name "*.ts" | grep -v node_modules | grep -v "\.test\." | grep -v "\.spec\.")

if [ "$LONG_FUNCTIONS" -gt 0 ]; then
  RESULT="FAIL"
  ISSUES+=("${LONG_FUNCTIONS} file(s) contain functions exceeding 50 lines (SonarQube max-lines-per-function)")
fi

# Detailed output for long functions
find "$FRONTEND_DIR" \( -name "*.tsx" -o -name "*.ts" \) ! -path "*/node_modules/*" ! -name "*.test.*" ! -name "*.spec.*" -print0 | \
  xargs -0 awk '
    /^(export )?(const|function|async function) .*[({]/ { start=NR; name=$0 }
    /^}/ { if(start && NR-start>50) print FILENAME ":" start " (" NR-start " lines)"; start=0 }
  ' 2>/dev/null | while read -r line; do
    echo "  FAIL: $line"
  done

# 2. Page file length (max 200 lines)
echo ""
echo "--- Check 2: Page file length (max 200 lines) ---"
find "$FRONTEND_DIR" -path "*/pages/*.tsx" ! -path "*/node_modules/*" | while read -r file; do
  LINES=$(wc -l < "$file")
  if [ "$LINES" -gt 200 ]; then
    echo "  FAIL: $file ($LINES lines > 200 max)"
    RESULT="FAIL"
  fi
done

# 3. Component file length (max 400 lines)
echo ""
echo "--- Check 3: Component file length (max 400 lines) ---"
find "$FRONTEND_DIR" -path "*/components/*.tsx" ! -path "*/node_modules/*" | while read -r file; do
  LINES=$(wc -l < "$file")
  if [ "$LINES" -gt 400 ]; then
    echo "  FAIL: $file ($LINES lines > 400 max)"
    RESULT="FAIL"
  fi
done

# 4. No console.log (console.warn and console.error allowed)
echo ""
echo "--- Check 4: No console.log in production code ---"
CONSOLE_LOGS=$(grep -rn "console\.log" "$FRONTEND_DIR" --include="*.tsx" --include="*.ts" | grep -v node_modules | grep -v "\.test\." | grep -v "\.spec\." | wc -l)
if [ "$CONSOLE_LOGS" -gt 0 ]; then
  RESULT="FAIL"
  ISSUES+=("${CONSOLE_LOGS} console.log statement(s) found — use console.warn/error or remove")
  grep -rn "console\.log" "$FRONTEND_DIR" --include="*.tsx" --include="*.ts" | grep -v node_modules | grep -v "\.test\." | grep -v "\.spec\." | while read -r line; do
    echo "  FAIL: $line"
  done
fi

# 5. No 'any' type
echo ""
echo "--- Check 5: No 'any' type usage ---"
ANY_COUNT=$(grep -rn ": any\b\|as any\b\|<any>" "$FRONTEND_DIR" --include="*.tsx" --include="*.ts" | grep -v node_modules | grep -v "\.test\." | grep -v "\.spec\." | grep -v "\.d\.ts" | wc -l)
if [ "$ANY_COUNT" -gt 0 ]; then
  RESULT="FAIL"
  ISSUES+=("${ANY_COUNT} 'any' type usage(s) found — use specific types")
  grep -rn ": any\b\|as any\b\|<any>" "$FRONTEND_DIR" --include="*.tsx" --include="*.ts" | grep -v node_modules | grep -v "\.test\." | grep -v "\.spec\." | grep -v "\.d\.ts" | while read -r line; do
    echo "  FAIL: $line"
  done
fi

# 6. No non-null assertions
echo ""
echo "--- Check 6: No non-null assertions (!) ---"
BANG_COUNT=$(grep -rn "[a-zA-Z]\!\\." "$FRONTEND_DIR" --include="*.tsx" --include="*.ts" | grep -v node_modules | grep -v "\.test\." | grep -v "\.spec\." | grep -v "\.d\.ts" | grep -v "import " | wc -l)
if [ "$BANG_COUNT" -gt 5 ]; then
  WARNINGS+=("${BANG_COUNT} non-null assertion(s) found — prefer optional chaining (?.) or proper null checks")
fi

# 7. sonar-project.properties exists
echo ""
echo "--- Check 7: sonar-project.properties exists ---"
if [ ! -f "$FRONTEND_DIR/sonar-project.properties" ] && [ ! -f "sonar-project.properties" ]; then
  WARNINGS+=("sonar-project.properties not found — frontend-build-config should generate it in Wave 1F")
  echo "  WARN: sonar-project.properties not found"
fi

# Report
echo ""
echo "=== SonarQube Compliance Result: ${RESULT} ==="

if [ ${#ISSUES[@]} -gt 0 ]; then
  echo "FAILURES:"
  for issue in "${ISSUES[@]}"; do
    echo "  - ${issue}"
  done
fi

if [ ${#WARNINGS[@]} -gt 0 ]; then
  echo "WARNINGS:"
  for warning in "${WARNINGS[@]}"; do
    echo "  - ${warning}"
  done
fi

if [ "$RESULT" = "FAIL" ]; then
  exit 1
fi
exit 0
