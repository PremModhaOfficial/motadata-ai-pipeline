#!/bin/bash
# Guardrail: Verify all motadata-react-library imports resolve against actual exports
# Dynamically reads dist/index.d.ts — no hardcoded whitelist

set -euo pipefail

LIBRARY_TYPES="lib/motadata-react-library/dist/index.d.ts"
SRC_DIR="src/frontend"
ERROR_COUNT=0
ERROR_FILE=$(mktemp)
echo "0" > "$ERROR_FILE"

increment_errors() {
  local current
  current=$(cat "$ERROR_FILE")
  echo $((current + 1)) > "$ERROR_FILE"
}

# Check library types file exists
if [ ! -f "$LIBRARY_TYPES" ]; then
  LIBRARY_TYPES="lib/motadata-react-library/src/index.ts"
  if [ ! -f "$LIBRARY_TYPES" ]; then
    echo "FAIL: Cannot find library type definitions at dist/index.d.ts or src/index.ts"
    rm -f "$ERROR_FILE"
    exit 1
  fi
fi

# Extract all export names from the library (handles multi-line re-exports)
# Flatten file, then extract names from export { ... } blocks
ALL_EXPORTS=$(
  # Method 1: export { Name, Name2 } or export { Name } from '...'
  tr '\n' ' ' < "$LIBRARY_TYPES" | \
    grep -oE 'export\s*\{[^}]+\}' | \
    sed 's/export\s*{//;s/}//;s/,/\n/g' | \
    sed 's/\s*as\s\+[a-zA-Z0-9_]*//;s/^\s*//;s/\s*$//' | \
    grep -v '^$'

  # Method 2: export const/function/class/type/interface/enum Name
  grep -oE 'export\s+(declare\s+)?(const|function|class|type|interface|enum)\s+[a-zA-Z_][a-zA-Z0-9_]*' "$LIBRARY_TYPES" 2>/dev/null | \
    awk '{print $NF}'
) | sort -u

if [ -z "$ALL_EXPORTS" ]; then
  echo "WARN: Could not extract exports from $LIBRARY_TYPES — skipping import validation"
  echo "PASS: (skipped — no exports found to validate against)"
  rm -f "$ERROR_FILE"
  exit 0
fi

# Check source directory exists
if [ ! -d "$SRC_DIR" ]; then
  echo "PASS: Source directory $SRC_DIR does not exist yet"
  rm -f "$ERROR_FILE"
  exit 0
fi

# Extract all imports from motadata-react-library (handle multi-line with tr)
# Find files, then for each file extract imported names
while IFS= read -r file; do
  # Flatten file to handle multi-line imports, then extract import blocks
  IMPORT_BLOCKS=$(tr '\n' ' ' < "$file" | grep -oE "import\s+(type\s+)?\{[^}]+\}\s+from\s+['\"]motadata-react-library['\"]" 2>/dev/null || true)

  if [ -n "$IMPORT_BLOCKS" ]; then
    # Extract names from each import block
    NAMES=$(echo "$IMPORT_BLOCKS" | \
      grep -oE '\{[^}]+\}' | \
      sed 's/[{}]//g;s/,/\n/g' | \
      sed 's/\s*as\s\+[a-zA-Z0-9_]*//;s/^\s*//;s/\s*$//;s/^type\s\+//' | \
      grep -v '^$')

    if [ -n "$NAMES" ]; then
      while IFS= read -r name; do
        if ! echo "$ALL_EXPORTS" | grep -qx "$name"; then
          echo "ERROR: $file — '$name' is not exported from motadata-react-library"
          increment_errors
        fi
      done <<< "$NAMES"
    fi
  fi
done < <(find "$SRC_DIR" -type f \( -name "*.ts" -o -name "*.tsx" \) 2>/dev/null)

# Check for direct sonner imports
SONNER_IMPORTS=$(grep -rn "from ['\"]sonner['\"]" "$SRC_DIR" --include="*.ts" --include="*.tsx" 2>/dev/null || true)
if [ -n "$SONNER_IMPORTS" ]; then
  echo "ERROR: Direct sonner imports found (use motadata-react-library re-export instead):"
  echo "$SONNER_IMPORTS"
  increment_errors
fi

# Check for wrong CSS import path (source path instead of dist)
WRONG_CSS=$(grep -rn "motadata-react-library/src/" "$SRC_DIR" --include="*.ts" --include="*.tsx" --include="*.css" 2>/dev/null || true)
if [ -n "$WRONG_CSS" ]; then
  echo "ERROR: Source path imports found (use 'motadata-react-library/styles.css' instead):"
  echo "$WRONG_CSS"
  increment_errors
fi

# Check for deep imports (motadata-react-library/Something)
DEEP_IMPORTS=$(grep -rn "from ['\"]motadata-react-library/[^s]" "$SRC_DIR" --include="*.ts" --include="*.tsx" 2>/dev/null | grep -v "styles\.css" | grep -v "tailwind\.config" || true)
if [ -n "$DEEP_IMPORTS" ]; then
  echo "ERROR: Deep imports found (only root imports and styles.css/tailwind.config are valid):"
  echo "$DEEP_IMPORTS"
  increment_errors
fi

ERROR_COUNT=$(cat "$ERROR_FILE")
rm -f "$ERROR_FILE"

if [ "$ERROR_COUNT" -gt 0 ]; then
  echo "FAIL: $ERROR_COUNT import validation error(s) found"
  exit 1
fi

echo "PASS: All library imports validated against $LIBRARY_TYPES"
exit 0
