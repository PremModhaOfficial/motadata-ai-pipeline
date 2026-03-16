---
name: tailwind-cva-patterns
description: Tailwind CSS styling patterns with mdt- prefix, CVA variant definitions, cn() class merging, responsive utilities, dark mode class patterns, and semantic color token usage for the Motadata frontend. All patterns align with the motadata-react-library's tailwind.config.ts. Use when generating or reviewing styled components.
---

# Tailwind CSS + CVA Patterns

Styling conventions for all frontend development using Tailwind CSS with the `mdt-` prefix and Class Variance Authority.

## When to Activate

- When writing className attributes on any component
- When creating CVA variant definitions
- When applying responsive styles or dark mode overrides
- When choosing between semantic tokens and raw color values
- When reviewing styling code for convention compliance
- Used by: component-generator, theme-generator, frontend-code-reviewer

## Critical Rules

### Rule 1: Always Use `mdt-` Prefix

Every Tailwind utility class MUST use the `mdt-` prefix:

```typescript
// CORRECT
<div className="mdt-flex mdt-gap-4 mdt-p-6 mdt-rounded-lg" />

// WRONG — missing prefix
<div className="flex gap-4 p-6 rounded-lg" />
```

### Rule 2: Always Use `cn()` for Class Merging

```typescript
import { cn } from 'motadata-react-library'

// CORRECT — cn() handles conflicts and conditionals
<div className={cn(
  'mdt-flex mdt-gap-4',
  isActive && 'mdt-bg-primary',
  isDisabled && 'mdt-opacity-50 mdt-pointer-events-none',
  className  // Always spread consumer's className last
)} />

// WRONG — string interpolation
<div className={`mdt-flex ${isActive ? 'mdt-bg-primary' : ''}`} />

// WRONG — array join
<div className={['mdt-flex', isActive && 'mdt-bg-primary'].filter(Boolean).join(' ')} />
```

### Rule 3: Semantic Color Tokens Only

Never use raw color values. Always use semantic tokens:

```typescript
// CORRECT — semantic tokens
'mdt-bg-background'          // Page background
'mdt-bg-primary'             // Primary action background
'mdt-text-foreground'        // Default text
'mdt-text-muted-foreground'  // Secondary text
'mdt-border-border'          // Default border
'mdt-bg-destructive'         // Error/danger background
'mdt-text-destructive'       // Error text
'mdt-bg-success'             // Success background
'mdt-bg-warning'             // Warning background
'mdt-bg-accent'              // Highlight/hover background

// WRONG — raw colors
'mdt-bg-blue-500'            // Hardcoded color
'mdt-text-gray-600'          // Hardcoded color
'mdt-border-slate-200'       // Hardcoded color
```

Available semantic tokens:

| Token | Light Mode | Purpose |
| --- | --- | --- |
| `background` | white | Page/section background |
| `foreground` | black | Primary text |
| `primary` / `primary-foreground` | black / white | Primary actions |
| `secondary` / `secondary-foreground` | neutral-20 / black | Secondary actions |
| `destructive` / `destructive-foreground` | red-65 / white | Danger/error |
| `warning` | orange-50 | Warning indicators |
| `success` | green-50 | Success indicators |
| `info` | blue-50 | Informational |
| `accent` | blue-10 | Hover/highlight |
| `muted` / `muted-foreground` | neutral-30 / neutral-100 | Subdued elements |
| `border` | neutral-40 | Borders |
| `input` | neutral-40 | Input borders |
| `ring` | black | Focus rings |

### Rule 4: Dark Mode via `.dark` Class

Dark mode is class-based. Use `dark:` prefix for overrides:

```typescript
// Component that works in both modes (semantic tokens auto-adapt)
<div className="mdt-bg-background mdt-text-foreground" />
// ^ Automatically white/black in light, dark-bg/white in dark

// When you need explicit dark mode override
<div className={cn(
  'mdt-bg-white dark:mdt-bg-neutral-160',
  'mdt-shadow-sm dark:mdt-shadow-none'
)} />
```

**Best practice:** Use semantic tokens — they auto-adapt to dark mode. Only use `dark:` prefix when semantic tokens don't cover your case.

## CVA Pattern

### Basic CVA Definition

```typescript
import { cva, type VariantProps } from 'class-variance-authority'

export const cardVariants = cva(
  // Base classes (always applied)
  'mdt-rounded-lg mdt-border mdt-border-border mdt-transition-colors',
  {
    variants: {
      variant: {
        default: 'mdt-bg-background',
        elevated: 'mdt-bg-background mdt-shadow-md',
        filled: 'mdt-bg-muted',
      },
      padding: {
        none: '',
        sm: 'mdt-p-3',
        md: 'mdt-p-4',
        lg: 'mdt-p-6',
      },
      interactive: {
        true: 'mdt-cursor-pointer hover:mdt-border-primary hover:mdt-shadow-sm',
        false: '',
      },
    },
    defaultVariants: {
      variant: 'default',
      padding: 'md',
      interactive: false,
    },
    compoundVariants: [
      {
        variant: 'elevated',
        interactive: true,
        className: 'hover:mdt-shadow-lg',
      },
    ],
  }
)

export type CardVariants = VariantProps<typeof cardVariants>
```

### Using CVA in Components

```typescript
interface CardProps
  extends React.ComponentPropsWithoutRef<'div'>,
    CardVariants {}

const Card = forwardRef<HTMLDivElement, CardProps>(
  ({ variant, padding, interactive, className, ...props }, ref) => (
    <div
      ref={ref}
      className={cn(cardVariants({ variant, padding, interactive }), className)}
      {...props}
    />
  )
)
```

### CVA Best Practices

- Export the variants function AND the type
- Always set `defaultVariants`
- Use `compoundVariants` for variant combinations, not conditional logic in components
- Base classes should contain shared styles only (border, transition, font)
- Boolean variants use `true`/`false` keys

## Responsive Patterns

Use Tailwind breakpoints with `mdt-` prefix:

```typescript
// Mobile-first responsive
<Grid
  className={cn(
    'mdt-grid-cols-1',        // Mobile: 1 column
    'sm:mdt-grid-cols-2',     // ≥640px: 2 columns
    'md:mdt-grid-cols-3',     // ≥768px: 3 columns
    'lg:mdt-grid-cols-4',     // ≥1024px: 4 columns
  )}
/>

// Hide/show at breakpoints
<div className="mdt-hidden md:mdt-block" />       // Hidden on mobile, visible on desktop
<div className="mdt-block md:mdt-hidden" />        // Visible on mobile, hidden on desktop

// Responsive spacing
<div className="mdt-p-4 md:mdt-p-6 lg:mdt-p-8" />

// Responsive text
<h1 className="mdt-text-xl md:mdt-text-2xl lg:mdt-text-3xl" />
```

## Spacing Scale

| Token | Value | Usage |
| --- | --- | --- |
| `mdt-gap-xs` / `mdt-p-1` | 4px | Tight spacing (icon gaps) |
| `mdt-gap-sm` / `mdt-p-2` | 8px | Compact spacing |
| `mdt-gap-md` / `mdt-p-4` | 16px | Default spacing |
| `mdt-gap-lg` / `mdt-p-6` | 24px | Section spacing |
| `mdt-gap-xl` / `mdt-p-8` | 32px | Large section spacing |

## Border Radius

```typescript
'mdt-rounded-sm'  // calc(var(--mdt-radius) - 4px)
'mdt-rounded-md'  // calc(var(--mdt-radius) - 2px)
'mdt-rounded-lg'  // var(--mdt-radius) — 0.5rem default
'mdt-rounded-full' // Fully rounded (pills, circles)
```

## Animation Classes

Pre-defined animations available:

```typescript
'mdt-animate-accordion-down'   // Collapsible open
'mdt-animate-accordion-up'     // Collapsible close
'mdt-animate-fade-in'          // Fade in
'mdt-animate-fade-out'         // Fade out
'mdt-animate-zoom-in'          // Scale up
'mdt-animate-zoom-out'         // Scale down
'mdt-animate-slide-in-from-top'
'mdt-animate-slide-in-from-bottom'
'mdt-animate-slide-in-from-left'
'mdt-animate-slide-in-from-right'
```

All animations: 200ms ease-out.

## Common Patterns

### Focus Ring

```typescript
'focus-visible:mdt-outline-none focus-visible:mdt-ring-2 focus-visible:mdt-ring-ring focus-visible:mdt-ring-offset-2'
```

### Disabled State

```typescript
'disabled:mdt-opacity-50 disabled:mdt-pointer-events-none'
// or for div-based components:
'aria-disabled:mdt-opacity-50 aria-disabled:mdt-pointer-events-none'
```

### Truncate Text

```typescript
'mdt-truncate'                    // Single line ellipsis
'mdt-line-clamp-2'               // 2 lines then ellipsis
```

### Scrollable Container

```typescript
'mdt-overflow-auto mdt-max-h-[400px]'  // Vertical scroll
'mdt-overflow-x-auto'                   // Horizontal scroll
```

## Anti-Patterns

```typescript
// NEVER: Inline styles for things Tailwind can do
style={{ marginTop: '16px' }}      // BAD — use mdt-mt-4

// NEVER: Raw hex/rgb colors
style={{ color: '#3b82f6' }}       // BAD — use semantic token

// NEVER: !important via Tailwind
'!mdt-text-red-500'               // BAD — fix specificity instead

// NEVER: Mix prefixed and unprefixed
'mdt-flex gap-4 p-6'              // BAD — all must have mdt-

// NEVER: Arbitrary values when a scale value exists
'mdt-p-[16px]'                    // BAD — use mdt-p-4
// OK when no scale value matches:
'mdt-max-w-[720px]'               // OK — no exact scale match
```

## Common Mistakes

1. **Missing `mdt-` prefix on Tailwind classes** — Every Tailwind utility class MUST use the `mdt-` prefix. Writing `flex gap-4` instead of `mdt-flex mdt-gap-4` means the classes won't match the project's Tailwind config and will have no effect. This is a code review BLOCKER.

2. **Using string interpolation instead of `cn()`** — Template literals like `` `mdt-p-4 ${isActive ? 'mdt-bg-primary' : ''}` `` don't resolve Tailwind class conflicts. `cn()` uses `tailwind-merge` internally to handle conflicting classes correctly (e.g., `mdt-p-4` vs `mdt-p-6`).

3. **Using raw color values instead of semantic tokens** — `mdt-bg-blue-500` or `mdt-text-gray-600` breaks dark mode and theme customization. Always use semantic tokens like `mdt-bg-primary`, `mdt-text-foreground`, `mdt-border-border` which auto-adapt to light/dark themes.

4. **Using arbitrary values when scale values exist** — `mdt-p-[16px]` should be `mdt-p-4`. Arbitrary values bypass the design system's spacing scale and create inconsistent spacing. Only use arbitrary values when no scale match exists (e.g., `mdt-max-w-[720px]`).

5. **Forgetting `defaultVariants` in CVA definitions** — Without `defaultVariants`, components render with no variant classes when props are omitted. Always define sensible defaults so the component looks correct without any variant props passed.
