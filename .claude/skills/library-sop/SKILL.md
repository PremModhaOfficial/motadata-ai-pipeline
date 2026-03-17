---
name: library-sop
description: Motadata React Library standard operating procedure for AI agents. Covers mandatory verification process (read dist/index.d.ts before importing), import rules, CSS setup, Tailwind preset, form component patterns, and common hallucination warnings. MUST be read before generating ANY import from motadata-react-library.
---

# Library SOP — Motadata React Library

Standard operating procedure for all agents generating code that imports from `motadata-react-library`. This skill teaches the PROCESS for safe library usage — agents verify exports at runtime from the actual library source, never from a hardcoded list.

## When to Activate
- When writing ANY import statement from `motadata-react-library`
- When creating form components that use library Form primitives
- When setting up Tailwind configuration for the project
- When reviewing code for correct library usage
- When generating test files that render library components
- Used by: form-generator, component-generator, page-generator, api-hook-generator, frontend-code-reviewer, frontend-test-generator, frontend-scaffolder, theme-generator, i18n-generator

## 1. Export Verification Process (MANDATORY)

**BEFORE writing ANY import from `motadata-react-library`, agents MUST:**

1. Read `lib/motadata-react-library/dist/index.d.ts` (or `lib/motadata-react-library/src/index.ts` if dist is unavailable)
2. Extract all `export` names from that file
3. Verify every name you intend to import actually exists in the exports
4. If a name does NOT exist, do NOT import it — find the correct alternative or create a project-level component

```typescript
// PROCESS: Before writing this...
import { Button, FormItem, Switch } from 'motadata-react-library';

// ...read dist/index.d.ts and verify:
// - Button → exists? YES → keep
// - FormItem → exists? NO → remove, use <div> wrapper
// - Switch → exists? NO, but MotadataSwitch exists → use MotadataSwitch
```

**Why this matters:** In the first pipeline run, 18 files had invalid imports because agents assumed component names without checking. This single step prevents the most common failure category.

## 2. Import Rules

### All imports from package root — NO deep imports

```typescript
// GOOD
import { Button, Dialog, DialogContent } from 'motadata-react-library';
import type { ButtonProps } from 'motadata-react-library';
import { cn } from 'motadata-react-library';

// BAD — deep imports do not exist
import { Button } from 'motadata-react-library/Button';
import { cn } from 'motadata-react-library/lib/utils';
```

### Type-only imports

```typescript
// GOOD
import type { ButtonProps, SelectOption } from 'motadata-react-library';

// BAD
import { ButtonProps } from 'motadata-react-library'; // not type-only
```

### CSS Import (required once at app root)

```typescript
// GOOD — dist path
import 'motadata-react-library/styles.css';

// BAD — source path (does not resolve via package exports)
import 'motadata-react-library/src/styles/globals.css';
// BAD — relative path to source (fragile)
import '../../../lib/motadata-react-library/src/styles/globals.css';
```

## 3. Tailwind Preset (MANDATORY)

The project's `tailwind.config.ts` MUST use the library's config as a preset. Without this, semantic color tokens (primary, secondary, destructive, muted, accent, card, popover, border, background, foreground, etc.) will NOT resolve, and all library components will have broken styles.

```typescript
// GOOD — inherits all library tokens
import type { Config } from 'tailwindcss';
import libraryConfig from 'motadata-react-library/tailwind.config';

export default {
  presets: [libraryConfig],
  prefix: 'mdt-',
  content: ['./src/frontend/**/*.{ts,tsx}', './index.html'],
  darkMode: 'class',
} satisfies Config;

// BAD — manually defining colors (will drift from library)
export default {
  prefix: 'mdt-',
  theme: {
    extend: {
      colors: {
        primary: 'hsl(var(--primary))', // DO NOT manually redefine
      }
    }
  }
} satisfies Config;
```

## 4. Form Components — Correct Pattern

The library exports: `Form`, `FormField`, `FormControl`, `FormLabel`, `FormMessage`.

There is **NO** `FormItem` export. Agents commonly hallucinate `FormItem` because shadcn/ui has it — this library does NOT.

```tsx
// GOOD — correct form pattern
import { Form, FormField, FormControl, FormLabel, FormMessage, Input } from 'motadata-react-library';

<FormField
  control={form.control}
  name="email"
  render={({ field }) => (
    <div className="mdt-space-y-2">
      <FormLabel>{t('fields.email')}</FormLabel>
      <FormControl>
        <Input {...field} />
      </FormControl>
      <FormMessage />
    </div>
  )}
/>

// BAD — FormItem does not exist
import { FormItem } from 'motadata-react-library'; // IMPORT ERROR
<FormItem>  {/* RUNTIME ERROR */}
  <FormLabel>Email</FormLabel>
  <FormControl><Input /></FormControl>
</FormItem>
```

## 5. Component Naming Exceptions

Some library components have non-obvious export names. Always verify via `dist/index.d.ts`, but be aware of these known cases:

| What you might expect | Actual export name | Reason |
|---|---|---|
| `Switch` | `MotadataSwitch` | Avoids conflict with React Router's Switch |
| `Toaster` | `Toast` + `toast` function | Different API than shadcn/ui's Toaster |

```tsx
// GOOD
import { MotadataSwitch } from 'motadata-react-library';
import { Toast, toast } from 'motadata-react-library';

toast.success('Saved!'); // function call, not a component mount

// BAD
import { Switch } from 'motadata-react-library';   // does not exist
import { Toaster } from 'motadata-react-library';   // does not exist
```

## 6. Transitive Dependencies — Do NOT Add Directly

The library re-exports certain functionality from its internal dependencies. Do NOT add these packages to the project's `package.json`:

- `sonner` — the `toast()` function is re-exported from the library
- `@radix-ui/*` — all Radix primitives are internal to the library

```json
// GOOD — package.json
{
  "dependencies": {
    "motadata-react-library": "file:lib/motadata-react-library"
  }
}

// BAD — adding transitive deps directly
{
  "dependencies": {
    "motadata-react-library": "file:lib/motadata-react-library",
    "sonner": "^1.7.0",
    "@radix-ui/react-dialog": "^1.0.0"
  }
}
```

## 7. Docker/Build Considerations

When building the frontend in Docker:

1. **Use `--ignore-scripts`** during `npm install` to prevent the library's `prepare: "husky"` script from failing (no `.git` directory inside Docker)
2. **CSS import must use dist path** (`motadata-react-library/styles.css`), not source path
3. **Tailwind preset must resolve** — ensure `lib/motadata-react-library/` is copied to the Docker build context before `npm install`

## Examples

### GOOD — Complete verification flow
```typescript
// Step 1: Agent reads lib/motadata-react-library/dist/index.d.ts
// Step 2: Finds exports: Button, Form, FormField, FormControl, FormLabel,
//         FormMessage, MotadataSwitch, Toast, toast, cn, ...
// Step 3: Writes imports using ONLY verified names

import { Button, Form, FormField, FormControl, FormLabel, FormMessage } from 'motadata-react-library';
import { MotadataSwitch } from 'motadata-react-library';
import { toast } from 'motadata-react-library';
import { cn } from 'motadata-react-library';
```

### BAD — Assuming exports without verification
```typescript
// Agent assumes shadcn/ui conventions without reading dist/index.d.ts
import { Button, FormItem, Switch, Card, Badge, Avatar, Label } from 'motadata-react-library';
// Result: 6 of 7 imports fail — only Button exists
```

## Common Mistakes

1. **Not reading `dist/index.d.ts` before importing** — This is the #1 cause of build failures. ALWAYS verify exports from the actual file, never assume.

2. **Importing `FormItem`** — Does not exist. Use `<div className="mdt-space-y-2">` as a wrapper between FormLabel and FormControl. This is the most common hallucination (15 files failed in first run).

3. **Importing `Switch` instead of `MotadataSwitch`** — The library deliberately uses a prefixed name. Always verify the exact export name from `dist/index.d.ts`.

4. **Adding `sonner` to package.json** — The `toast()` function comes from the library. Adding sonner directly causes version conflicts and duplicate bundles.

5. **Using source CSS path** — `import 'motadata-react-library/styles.css'` is the only valid CSS import. Source paths (`/src/styles/globals.css`) do not resolve via the package's exports field.

6. **Missing Tailwind preset** — Without `presets: [libraryConfig]` in `tailwind.config.ts`, semantic tokens like `mdt-bg-background`, `mdt-text-foreground`, `mdt-border-border` will not work. This broke all component styling in the first run.

7. **Assuming shadcn/ui component catalog** — This library is NOT shadcn/ui. Components like Card, Badge, Avatar, AlertDialog, Calendar, DatePicker, Breadcrumb, Progress, Slider may or may not exist. ALWAYS verify from `dist/index.d.ts`.
