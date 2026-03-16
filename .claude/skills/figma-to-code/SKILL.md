---
name: figma-to-code
description: Figma MCP extraction workflow for the Motadata frontend. Covers design token mapping from Figma variables to Tailwind semantic tokens, component matching from Figma components to motadata-react-library, layout analysis, responsive inference, dark mode extraction, and the complete figma-analyzer workflow from Figma URL to structured design spec. Use when processing Figma URLs to generate frontend code.
---

# Figma to Code Workflow

Design extraction and code generation from Figma using the Figma MCP server.

## When to Activate

- When a Figma URL is provided for a user story
- When extracting design tokens from Figma variables
- When matching Figma components to motadata-react-library components
- When analyzing layout structure for component hierarchy
- Used by: figma-analyzer, theme-generator, ui-architect

## Complete Workflow

```text
Step 1: Extract Figma URL Parts
  Input: https://www.figma.com/design/{fileKey}/{fileName}?node-id={nodeId}
  Parse: fileKey, nodeId (convert "-" to ":" in nodeId)

Step 2: Get Design Context (Primary Tool)
  Tool: get_design_context(fileKey, nodeId)
  Returns: Code reference, screenshot, contextual hints

Step 3: Get Screenshot (Visual Reference)
  Tool: get_screenshot(fileKey, nodeId)
  Returns: Visual screenshot for layout analysis

Step 4: Get Variable Definitions (Design Tokens)
  Tool: get_variable_defs(fileKey)
  Returns: Color, spacing, typography variables

Step 5: Get Metadata (Component Properties)
  Tool: get_metadata(fileKey, nodeId)
  Returns: Component variants, auto-layout, constraints

Step 6: Map to Project Stack
  - Map Figma components → motadata-react-library components
  - Map Figma variables → Tailwind semantic tokens (mdt- prefix)
  - Map Figma auto-layout → Tailwind flex/grid classes
  - Map Figma text styles → Tailwind typography classes
  - Identify missing components → log to missing-components-log.md
```

## Figma URL Parsing

```typescript
interface FigmaUrlParts {
  fileKey: string
  nodeId: string | null
}

function parseFigmaUrl(url: string): FigmaUrlParts {
  const urlObj = new URL(url)
  const pathParts = urlObj.pathname.split('/')

  // Handle branch URLs: /design/:fileKey/branch/:branchKey/:fileName
  const branchIndex = pathParts.indexOf('branch')
  const fileKey = branchIndex >= 0
    ? pathParts[branchIndex + 1]!
    : pathParts[2]!  // /design/:fileKey/:fileName

  // node-id parameter: convert "-" to ":"
  const rawNodeId = urlObj.searchParams.get('node-id')
  const nodeId = rawNodeId ? rawNodeId.replace('-', ':') : null

  return { fileKey, nodeId }
}
```

## Design Token Mapping

### Color Mapping (Figma Variables → Semantic Tokens)

| Figma Variable | Tailwind Token | Usage |
| --- | --- | --- |
| `colors/background` | `mdt-bg-background` | Page/section background |
| `colors/foreground` | `mdt-text-foreground` | Primary text |
| `colors/primary` | `mdt-bg-primary` | Primary action |
| `colors/primary-foreground` | `mdt-text-primary-foreground` | Text on primary |
| `colors/secondary` | `mdt-bg-secondary` | Secondary action |
| `colors/destructive` | `mdt-bg-destructive` | Danger/error |
| `colors/warning` | `mdt-bg-warning` | Warning |
| `colors/success` | `mdt-bg-success` | Success |
| `colors/muted` | `mdt-bg-muted` | Subdued elements |
| `colors/muted-foreground` | `mdt-text-muted-foreground` | Secondary text |
| `colors/border` | `mdt-border-border` | Default border |
| `colors/accent` | `mdt-bg-accent` | Hover/highlight |

### Spacing Mapping

| Figma Spacing | Tailwind Class |
| --- | --- |
| 4px | `mdt-p-1` / `mdt-gap-1` |
| 8px | `mdt-p-2` / `mdt-gap-2` |
| 12px | `mdt-p-3` / `mdt-gap-3` |
| 16px | `mdt-p-4` / `mdt-gap-4` |
| 24px | `mdt-p-6` / `mdt-gap-6` |
| 32px | `mdt-p-8` / `mdt-gap-8` |
| 48px | `mdt-p-12` / `mdt-gap-12` |

### Typography Mapping

| Figma Text Style | Tailwind Classes |
| --- | --- |
| Heading 1 (32px, Bold) | `mdt-text-3xl mdt-font-bold` |
| Heading 2 (24px, Semibold) | `mdt-text-2xl mdt-font-semibold` |
| Heading 3 (20px, Semibold) | `mdt-text-xl mdt-font-semibold` |
| Body (16px, Regular) | `mdt-text-base` (default) |
| Body Small (14px, Regular) | `mdt-text-sm` |
| Caption (12px, Regular) | `mdt-text-xs` |
| Label (14px, Medium) | `mdt-text-sm mdt-font-medium` |

## Component Matching

### Figma Component → Library Component Map

When analyzing a Figma design, match Figma components to library equivalents:

```typescript
const componentMap: Record<string, string> = {
  // Figma component name → motadata-react-library import
  'Button': 'Button',
  'Button/Primary': 'Button variant="default"',
  'Button/Secondary': 'Button variant="secondary"',
  'Button/Destructive': 'Button variant="destructive"',
  'Button/Ghost': 'Button variant="ghost"',
  'Button/Outline': 'Button variant="outline"',
  'Input': 'Input',
  'Input/With Label': 'Input + label',
  'Input/With Error': 'Input aria-invalid + FieldError',
  'Checkbox': 'Checkbox',
  'Radio': 'Radio',
  'Switch': 'Switch',
  'Select': 'Select',
  'Dialog': 'Dialog',
  'Sheet': 'Sheet',
  'Tabs': 'Tabs',
  'Table': 'Table',
  'Badge': 'TagPill',
  'Avatar': '(project-level — log missing)',
  'Card': '(project-level — log missing)',
  'Tooltip': 'Tooltip',
  'Dropdown': 'DropdownMenu',
  'Toast': 'Toast',
  'Pagination': 'Pagination',
  'Skeleton': 'Skeleton',
  'Spinner': 'Spinner',
  'Separator': 'Separator',
}
```

### Missing Component Handling

If a Figma component has no library equivalent:

1. Check if it can be composed from existing library components
2. If not, create at project level in `src/frontend/components/common/`
3. Log to `docs/frontend/missing-components-log.md`

```markdown
| Component | Created At | Reason | Radix Primitive Used | Story Reference | Priority |
| --- | --- | --- | --- | --- | --- |
| Avatar | src/components/common/Avatar/ | No library Avatar component | N/A | US-TM-01.1.01 | Medium |
```

## Layout Analysis

### Figma Auto-Layout → Tailwind Flex/Grid

| Figma Property | Tailwind Class |
| --- | --- |
| Auto-Layout: Horizontal | `mdt-flex mdt-flex-row` |
| Auto-Layout: Vertical | `mdt-flex mdt-flex-col` |
| Auto-Layout: Wrap | `mdt-flex mdt-flex-wrap` |
| Spacing: X | `mdt-gap-{n}` (map px to scale) |
| Padding: Top/Bottom/Left/Right | `mdt-pt-{n} mdt-pb-{n} mdt-pl-{n} mdt-pr-{n}` |
| Alignment: Center | `mdt-items-center mdt-justify-center` |
| Alignment: Space Between | `mdt-justify-between` |
| Fill Container | `mdt-w-full` / `mdt-flex-1` |
| Hug Contents | `mdt-w-auto` / `mdt-shrink-0` |
| Fixed Width | `mdt-w-[{n}px]` (if no scale match) |

### Figma Grid → Tailwind Grid

| Figma Property | Tailwind Class |
| --- | --- |
| Grid: 2 columns | `mdt-grid mdt-grid-cols-2` |
| Grid: 3 columns | `mdt-grid mdt-grid-cols-3` |
| Grid: Auto-fill | `mdt-grid mdt-grid-cols-[repeat(auto-fill,minmax(250px,1fr))]` |

## Responsive Inference

Figma designs are typically desktop-first. Agents infer mobile behavior:

```text
If Figma shows:
  - 3-column grid → md:mdt-grid-cols-3 sm:mdt-grid-cols-2 mdt-grid-cols-1
  - Side-by-side layout → md:mdt-flex-row mdt-flex-col
  - Large padding (32px+) → lg:mdt-p-8 md:mdt-p-6 mdt-p-4
  - Sidebar visible → md:mdt-block mdt-hidden (with toggle on mobile)
```

## Dark Mode Extraction

```text
Step 1: Check if Figma file has dark mode variants
  - Look for "Dark" mode in get_variable_defs
  - Or check for dark-themed frames/pages

Step 2: If dark mode variables exist:
  - Map dark mode colors to CSS custom properties
  - Verify semantic tokens auto-switch (they should via tailwind.config.ts)

Step 3: If no dark mode in Figma:
  - Use semantic tokens (they auto-adapt)
  - Only add dark: overrides for custom elements not covered by tokens
```

## Output: Design Spec

The figma-analyzer produces a structured design spec consumed by downstream agents:

```markdown
# Design Spec: {Page/Component Name}
<!-- Extracted from: {Figma URL} | Story: {US-XXX} -->

## Component Hierarchy
- PageWrapper (flex col)
  - Header (flex row, justify-between)
    - Title (h1, text-2xl, font-semibold)
    - Actions (flex row, gap-2)
      - Button (library: Button, variant="default")
      - Button (library: Button, variant="secondary")
  - Content (flex col, gap-4)
    - SearchBar (library: Input, type="search")
    - DataTable (project-level: DataTable)

## Library Components Used
- Button (variant: default, secondary)
- Input (type: search)
- Table, TableHeader, TableRow, TableCell

## Missing Components (to create)
- DataTable — sortable, filterable table wrapper

## Design Tokens
- Background: mdt-bg-background
- Text: mdt-text-foreground
- Border: mdt-border-border
- Spacing: mdt-gap-4 (16px between sections)

## Responsive Notes
- Desktop: 3-column layout
- Tablet: 2-column layout
- Mobile: single column, hamburger menu

## Dark Mode Notes
- All semantic tokens — auto-adapts
- Custom shadow on cards: dark:mdt-shadow-none
```

## Anti-Patterns

```typescript
// NEVER: Copy Figma MCP output directly as final code
// The MCP returns React+Tailwind reference — ALWAYS adapt to project conventions

// NEVER: Use raw hex colors from Figma
'bg-[#3B82F6]'  // BAD — map to semantic token
'mdt-bg-primary'  // GOOD

// NEVER: Use absolute positioning from Figma without justification
'mdt-absolute mdt-top-[47px] mdt-left-[23px]'  // BAD — Figma artifact
'mdt-flex mdt-items-center mdt-gap-2'  // GOOD — use flex/grid

// NEVER: Skip library component matching
// Always check motadata-react-library before creating custom components

// NEVER: Ignore responsive behavior
// Figma is static — always add responsive breakpoints
```

## Common Mistakes

1. **Copying Figma MCP output directly as final code** — The `get_design_context` tool returns React+Tailwind reference code, NOT production code. Always adapt to project conventions: `mdt-` prefix, `motadata-react-library` components, semantic tokens, i18n strings.

2. **Using raw hex colors from Figma** — Figma outputs colors like `bg-[#3B82F6]`. Always map these to semantic tokens (`mdt-bg-primary`). Hex values break dark mode and make theme changes impossible.

3. **Using absolute positioning from Figma** — Figma's frame-based layout produces `absolute top-[47px] left-[23px]`. This is a Figma artifact, not a responsive layout. Convert to `mdt-flex` or `mdt-grid` with proper gap/alignment classes.

4. **Skipping library component matching** — Before creating a custom component, always check if `motadata-react-library` has an equivalent. Creating a custom Button when the library already has one wastes effort and creates inconsistency.

5. **Ignoring responsive behavior** — Figma designs are static desktop mockups. Always add responsive breakpoints: 3-column grids become 2-column on tablet and 1-column on mobile. Sidebars become hidden with toggle on mobile.
