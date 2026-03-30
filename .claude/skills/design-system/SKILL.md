---
name: design-system
description: Motadata React Library component catalog, props API, CVA variants, usage patterns, and import conventions. This is the primary reference for all frontend agents when generating UI code. Covers 40+ components built on Radix UI with Tailwind CSS (mdt- prefix) and Class Variance Authority. Use when any frontend agent needs to select, compose, or configure a UI component.
---

# Design System — Motadata React Library

Complete reference for the custom component library used across all frontend development.

## When to Activate

- When selecting which component to use for a UI requirement
- When writing JSX that imports from the component library
- When checking if a component exists before creating a new one
- When composing sub-components (Dialog, Sheet, Sidebar, etc.)
- When applying variants (size, intent, color) to a component
- When integrating forms with the library's Form components
- Used by: ALL frontend agents

## CRITICAL: Library SOP — Read Before Any Import

Before generating ANY import from `motadata-react-library`, read `/library-sop` for the mandatory export verification process. Agents MUST read `lib/motadata-react-library/dist/index.d.ts` to verify every import name actually exists. The catalog below is a summary — the actual library source is the authoritative reference.

## Package Info

- **Package:** `motadata-react-library`
- **Source:** Local at `lib/motadata-react-library/` (resolved via `"file:lib/motadata-react-library"` in package.json)
- **Import:** `import { Button, Dialog, Select } from 'motadata-react-library'`
- **Styles:** `import 'motadata-react-library/styles.css'` (required once in app root — NOT source path)
- **Utility:** `import { cn } from 'motadata-react-library'`

## Shared Types

```typescript
type Size = 'xs' | 'sm' | 'md' | 'lg' | 'xl'
type Intent = 'primary' | 'secondary' | 'destructive' | 'success' | 'warning' | 'info'

interface ControlledProps<T> {
  value?: T
  defaultValue?: T
  onChange?: (value: T) => void
}

interface WithChildren { children?: ReactNode }
interface WithDisabled { disabled?: boolean }
interface WithLoading { loading?: boolean }
interface WithClassName { className?: string }
interface AsChildProps { asChild?: boolean }
```

## Component Summary

For detailed props API and usage examples, see [reference/components.md](reference/components.md).

| Category | Component | Import | Key Props |
| --- | --- | --- | --- |
| **Actions** | Button | `Button` | variant, size, shape, color, loading, leftIcon, rightIcon |
| | ButtonGroup | `ButtonGroup` | variant, size, orientation, attached |
| | Toggle | `Toggle` | variant, size, pressed, onPressedChange |
| | ToggleGroup | `ToggleGroup, ToggleGroupItem` | type (single/multiple), value, onValueChange |
| **Forms** | Input | `Input` | size, hasError, label, error, startAdornment, endAdornment |
| | Textarea | `Textarea` | size, hasError, minRows, maxRows, showCharCount |
| | Select | `Select` | mode (single/multiple), options, searchable, clearable, pills |
| | Combobox | `Combobox` | options, searchable, renderOption, renderTrigger |
| | Checkbox | `Checkbox` | variant, label, checked, onCheckedChange |
| | Radio | `RadioGroup, RadioGroupItem` | value, onValueChange, orientation |
| | Switch | `MotadataSwitch` | checked, onCheckedChange |
| | OTPInput | `OTPInput` | length, onComplete, inputType |
| | Form | `Form, FormField, FormLabel, FormControl, FormMessage` | RHF integration. **NO `FormItem` export exists — use `<div>` wrapper.** |
| **Overlays** | Dialog | `Dialog, DialogTrigger, DialogContent, DialogHeader, DialogTitle, DialogFooter, DialogClose` | open, onOpenChange |
| | Sheet | `Sheet, SheetContent` | side (top/bottom/left/right) |
| | Popover | `Popover, PopoverTrigger, PopoverContent` | side, align, sideOffset |
| | Tooltip | `TooltipProvider, Tooltip, TooltipTrigger, TooltipContent` | delayDuration |
| | DropdownMenu | `DropdownMenu, DropdownMenuTrigger, DropdownMenuContent, DropdownMenuItem` | Sub-component composition |
| | HoverCard | `HoverCard, HoverCardTrigger, HoverCardContent` | openDelay, closeDelay |
| | Toast | `Toast, toast` | toast.success(), toast.error(), toast.promise() |
| | Command | `CommandDialog, CommandInput, CommandList, CommandItem` | Command palette pattern |
| **Layout** | Flex | `Flex` | direction, wrap, justify, align, gap |
| | Grid | `Grid` | columns (1-12), rows, gap |
| | Stack | `Stack` | direction, gap, align |
| | Container | `Container` | size, centered |
| | Separator | `Separator` | orientation, decorative |
| | ScrollArea | `ScrollArea, ScrollBar` | orientation |
| | Resizable | `ResizablePanelGroup, ResizablePanel, ResizableHandle` | direction, defaultSize |
| **Navigation** | Tabs | `Tabs, TabsList, TabsTrigger, TabsContent` | variant (default/underline/card/pills) |
| | Sidebar | `Sidebar, SidebarHeader, SidebarContent, SidebarItem, SidebarCollapse` | collapsible, variant, side |
| | Toolbar | `Toolbar, ToolbarSection, ToolbarSpacer` | orientation |
| | Pagination | `Pagination, PaginationContent, PaginationItem, PaginationLink` | Standard pagination |
| **Data Display** | Table | `Table, TableHeader, TableBody, TableRow, TableHead, TableCell` | Sub-component composition |
| | Icon | `Icon` | name, size, color |
| | TagPill | `TagPill` | variant, size, closable, label |
| | Item | `Item` | variant, size, selected, startContent, endContent |
| | Skeleton | `Skeleton` | variant (default/circle/text) |
| | Spinner | `Spinner` | size, color |

## Mandatory Patterns

### 1. Always use `cn()` for class merging

```typescript
// CORRECT
<div className={cn('mdt-p-4', isActive && 'mdt-bg-primary', className)} />

// WRONG
<div className={`mdt-p-4 ${isActive ? 'mdt-bg-primary' : ''} ${className}`} />
```

### 2. Always use semantic color tokens

The library defines these semantic tokens via CSS variables (`--mdt-*`). Use the Tailwind class equivalents:

**Core semantic tokens (light + dark mode auto-switch):**
| Token | Tailwind Class | Purpose |
|-------|---------------|---------|
| `background` / `foreground` | `mdt-bg-background`, `mdt-text-foreground` | Page background, primary text |
| `primary` / `primary-foreground` | `mdt-bg-primary`, `mdt-text-primary-foreground` | Primary actions |
| `secondary` / `secondary-foreground` | `mdt-bg-secondary` | Secondary actions |
| `destructive` / `destructive-foreground` | `mdt-bg-destructive`, `mdt-text-destructive` | Error/danger |
| `muted` / `muted-foreground` | `mdt-bg-muted`, `mdt-text-muted-foreground` | Subdued backgrounds, secondary text |
| `accent` / `accent-foreground` | `mdt-bg-accent`, `mdt-text-accent-foreground` | Highlight/hover |
| `card` / `card-foreground` | `mdt-bg-card` | Card surfaces |
| `popover` / `popover-foreground` | `mdt-bg-popover` | Popover/dropdown surfaces |
| `border` | `mdt-border-border` | Borders |
| `input` | `mdt-border-input` | Input field borders |
| `ring` | `mdt-ring-ring` | Focus ring |

**Status tokens (use these for status indicators):**
| Token | Tailwind Class | Purpose |
|-------|---------------|---------|
| `success` / `success-foreground` | `mdt-bg-success`, `mdt-text-success` | Success states |
| `warning` / `warning-foreground` | `mdt-bg-warning`, `mdt-text-warning` | Warning states |
| `info` / `info-foreground` | `mdt-bg-info`, `mdt-text-info` | Info states |

**Sidebar tokens (for dashboard sidebar):**
| Token | Tailwind Class | Purpose |
|-------|---------------|---------|
| `sidebar-background` | `mdt-bg-sidebar-background` | Sidebar background |
| `sidebar-foreground` | `mdt-text-sidebar-foreground` | Sidebar text |
| `sidebar-primary` | `mdt-bg-sidebar-primary` | Active sidebar item |
| `sidebar-accent` | `mdt-bg-sidebar-accent` | Sidebar hover state |
| `sidebar-border` | `mdt-border-sidebar-border` | Sidebar borders |
| `sidebar-ring` | `mdt-ring-sidebar-ring` | Sidebar focus ring |

**Chart tokens (for dashboard charts/graphs):**
| Token | Tailwind Class | Purpose |
|-------|---------------|---------|
| `chart-1` through `chart-5` | `mdt-bg-chart-1`, etc. | Chart color series |

**Color scales (for custom component variants — use sparingly, prefer semantic tokens):**
- Neutral: `--mdt-neutral-10` through `--mdt-neutral-160` (16 shades)
- Red: `--mdt-red-05` through `--mdt-red-100` (12 shades)
- Orange: `--mdt-orange-05` through `--mdt-orange-100`
- Yellow: `--mdt-yellow-05` through `--mdt-yellow-90`
- Green: `--mdt-green-05` through `--mdt-green-100`
- Blue: `--mdt-blue-05` through `--mdt-blue-100`
- Purple: `--mdt-purple-05` through `--mdt-purple-100`

**Typography tokens:**
- `--mdt-font-sans` — Primary font family
- `--mdt-font-mono` — Monospace font family

```typescript
// CORRECT — use semantic tokens
<div className="mdt-bg-primary mdt-text-primary-foreground" />
<div className="mdt-bg-success mdt-text-success-foreground" />
<div className="mdt-bg-sidebar-background mdt-text-sidebar-foreground" />

// WRONG — hardcoded color scale (use semantic instead)
<div className="mdt-bg-blue-500 mdt-text-white" />
```

### 3. Always prefix Tailwind classes with `mdt-`

```typescript
// CORRECT
<div className="mdt-flex mdt-gap-4 mdt-p-6" />

// WRONG
<div className="flex gap-4 p-6" />
```

### 4. Sub-component composition pattern

```typescript
// CORRECT — composition
<Dialog>
  <DialogTrigger><Button>Open</Button></DialogTrigger>
  <DialogContent>
    <DialogHeader><DialogTitle>Title</DialogTitle></DialogHeader>
    <DialogFooter><Button>Save</Button></DialogFooter>
  </DialogContent>
</Dialog>

// WRONG — monolithic
<Dialog title="Title" trigger={<Button>Open</Button>} footer={<Button>Save</Button>} />
```

## Component Lookup Decision Tree

```text
Need a component?
  │
  ├── Is it in the catalog above?
  │     YES → Import from 'motadata-react-library'. Done.
  │
  ├── Can it be composed from existing library components?
  │     YES → Compose. No new component needed.
  │
  └── Not in library and cannot compose?
        → Create in src/components/common/
        → Follow library patterns (forwardRef, CVA, cn(), mdt- prefix)
        → Log in docs/frontend/missing-components-log.md
```

## Common Mistakes

1. **Importing non-existent components** — Always check the catalog above before assuming a component exists. If not listed, it needs to be created at project level.
2. **Using `Switch` instead of `MotadataSwitch`** — The library exports `MotadataSwitch` to avoid naming conflict with React Router's Switch. Using the wrong name causes import errors.
3. **Skipping `TooltipProvider` wrapper** — Tooltip requires `<TooltipProvider>` at the app root. Without it, tooltips silently fail to render.
4. **Passing children to leaf components** — Components like `Input`, `Separator`, and `Skeleton` do not accept children. Use props (label, placeholder) instead.
5. **Using monolithic props instead of composition** — Dialog, Sheet, Tabs, DropdownMenu all use sub-component composition. Passing JSX as props (title={<h2>...</h2>}) breaks the pattern.
6. **Importing `FormItem` from the library** — `FormItem` does not exist. The library exports `Form, FormField, FormControl, FormLabel, FormMessage`. Use a plain `<div className="mdt-space-y-2">` wrapper between form fields. See `/library-sop` for the full verification process.
7. **Adding `sonner` to package.json** — The `toast()` function and `Toast` component are re-exported from `motadata-react-library`. Adding sonner directly causes version conflicts. Import `{ Toast, toast }` from the library.
