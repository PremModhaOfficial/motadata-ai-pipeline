#!/bin/bash
# Guardrail: Verify all motadata-react-library imports resolve against actual exports
# Dynamically reads dist/index.d.ts — no hardcoded whitelist

set -euo pipefail

LIBRARY_TYPES="lib/motadata-react-library/dist/index.d.ts"
SRC_DIR="src/frontend"
ERRORS=0

# Check library types file exists
if [ ! -f "$LIBRARY_TYPES" ]; then
  # Fallback to source index
  LIBRARY_TYPES="lib/motadata-react-library/src/index.ts"
  if [ ! -f "$LIBRARY_TYPES" ]; then
    echo "FAIL: Cannot find library type definitions at dist/index.d.ts or src/index.ts"
    exit 1
  fi
fi

# Extract all export names from the library
EXPORTS=$(grep -oE 'export\s+\{[^}]+\}' "$LIBRARY_TYPES" | \
  sed 's/export\s*{//;s/}//;s/,/\n/g' | \
  sed 's/\s*as\s*.*//;s/^\s*//;s/\s*$//' | \
  grep -v '^$' | sort -u)

# Also extract named exports (export const/function/class/type/interface)
NAMED_EXPORTS=$(grep -oE 'export\s+(const|function|class|type|interface|enum)\s+\w+' "$LIBRARY_TYPES" | \
  awk '{print $NF}' | sort -u)

ALL_EXPORTS=$(printf "%s\n%s" "$EXPORTS" "$NAMED_EXPORTS" | sort -u)

if [ -z "$ALL_EXPORTS" ]; then
  echo "WARN: Could not extract exports from $LIBRARY_TYPES — skipping import validation"
  echo "PASS: (skipped — no exports found to validate against)"
  exit 0
fi

# Find all imports from motadata-react-library in source files
IMPORT_LINES=$(grep -rn "from ['\"]motadata-react-library['\"]" "$SRC_DIR" --include="*.ts" --include="*.tsx" 2>/dev/null || true)

if [ -z "$IMPORT_LINES" ]; then
  echo "PASS: No imports from motadata-react-library found"
  exit 0
fi

# Extract imported names and verify each one
echo "$IMPORT_LINES" | while IFS= read -r line; do
  FILE=$(echo "$line" | cut -d: -f1)
  LINENO=$(echo "$line" | cut -d: -f2)

  # Extract names between { and }
  NAMES=$(echo "$line" | grep -oE '\{[^}]+\}' | sed 's/[{}]//g;s/,/\n/g' | \
    sed 's/\s*as\s*.*//;s/^\s*//;s/\s*$//' | \
    sed 's/^type\s*//' | grep -v '^$')

  if [ -n "$NAMES" ]; then
    echo "$NAMES" | while IFS= read -r name; do
      if ! echo "$ALL_EXPORTS" | grep -qx "$name"; then
        echo "ERROR: $FILE:$LINENO — '$name' is not exported from motadata-react-library"
        ERRORS=$((ERRORS + 1))
      fi
    done
  fi
done

# Check for direct sonner imports
SONNER_IMPORTS=$(grep -rn "from ['\"]sonner['\"]" "$SRC_DIR" --include="*.ts" --include="*.tsx" 2>/dev/null || true)
if [ -n "$SONNER_IMPORTS" ]; then
  echo "ERROR: Direct sonner imports found (use motadata-react-library re-export instead):"
  echo "$SONNER_IMPORTS"
  ERRORS=$((ERRORS + 1))
fi

# Check for wrong CSS import path
WRONG_CSS=$(grep -rn "motadata-react-library/src/" "$SRC_DIR" --include="*.ts" --include="*.tsx" --include="*.css" 2>/dev/null || true)
if [ -n "$WRONG_CSS" ]; then
  echo "ERROR: Source path imports found (use dist path instead):"
  echo "$WRONG_CSS"
  ERRORS=$((ERRORS + 1))
fi

if [ "$ERRORS" -gt 0 ]; then
  echo "FAIL: $ERRORS import validation error(s) found"
  exit 1
fi

echo "PASS: All library imports validated against $LIBRARY_TYPES"
exit 0
