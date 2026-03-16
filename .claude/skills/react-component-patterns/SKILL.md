---
name: react-component-patterns
description: React 18+ component patterns for the Motadata frontend. Covers forwardRef with displayName, composition over props, controlled/uncontrolled dual support, error boundaries, Suspense with lazy loading, render props, polymorphic components, and performance optimization with memo/useMemo/useCallback. All patterns align with the motadata-react-library conventions. Use when generating or reviewing React components.
---

# React Component Patterns

Canonical React 18+ patterns for all frontend component development.

## When to Activate

- When creating a new project-level component in `src/components/common/`
- When creating feature-specific components in `src/features/<feature>/components/`
- When reviewing component code for pattern compliance
- When deciding between composition vs props for a component API
- Used by: component-generator, page-generator, frontend-code-reviewer

## Component File Structure

Every component follows this structure:

```text
src/components/common/<ComponentName>/
  ├── <ComponentName>.tsx        # Main component
  ├── <ComponentName>.types.ts   # Type definitions (if complex)
  ├── <ComponentName>.test.tsx   # Unit tests (MANDATORY)
  └── index.ts                   # Re-exports
```

For simple components, types can live in the `.tsx` file.

## Pattern 1: forwardRef + displayName (MANDATORY)

Every component MUST use `forwardRef` and set `displayName`:

```typescript
import { forwardRef } from 'react'
import { cn } from 'motadata-react-library'

interface CardProps extends React.ComponentPropsWithoutRef<'div'> {
  variant?: 'default' | 'bordered'
}

const Card = forwardRef<HTMLDivElement, CardProps>(
  ({ variant = 'default', className, children, ...props }, ref) => (
    <div
      ref={ref}
      className={cn(
        'mdt-rounded-lg mdt-p-4',
        variant === 'bordered' && 'mdt-border mdt-border-border',
        className
      )}
      {...props}
    >
      {children}
    </div>
  )
)
Card.displayName = 'Card'

export { Card }
export type { CardProps }
```

## Pattern 2: CVA Variants (MANDATORY for styled components)

Use Class Variance Authority for all variant-based styling:

```typescript
import { forwardRef } from 'react'
import { cva, type VariantProps } from 'class-variance-authority'
import { cn } from 'motadata-react-library'

const badgeVariants = cva(
  'mdt-inline-flex mdt-items-center mdt-rounded-full mdt-font-medium',
  {
    variants: {
      variant: {
        default: 'mdt-bg-primary mdt-text-primary-foreground',
        success: 'mdt-bg-success/10 mdt-text-success',
        warning: 'mdt-bg-warning/10 mdt-text-warning',
        destructive: 'mdt-bg-destructive/10 mdt-text-destructive',
      },
      size: {
        sm: 'mdt-px-2 mdt-py-0.5 mdt-text-xs',
        md: 'mdt-px-2.5 mdt-py-1 mdt-text-sm',
        lg: 'mdt-px-3 mdt-py-1.5 mdt-text-base',
      },
    },
    defaultVariants: {
      variant: 'default',
      size: 'md',
    },
  }
)

type BadgeVariants = VariantProps<typeof badgeVariants>

interface BadgeProps
  extends React.ComponentPropsWithoutRef<'span'>,
    BadgeVariants {
  label: string
}

const Badge = forwardRef<HTMLSpanElement, BadgeProps>(
  ({ variant, size, label, className, ...props }, ref) => (
    <span
      ref={ref}
      className={cn(badgeVariants({ variant, size }), className)}
      {...props}
    >
      {label}
    </span>
  )
)
Badge.displayName = 'Badge'

export { Badge, badgeVariants }
export type { BadgeProps, BadgeVariants }
```

## Pattern 3: Composition Over Props

Prefer sub-component composition for complex components:

```typescript
// CORRECT — Composition pattern
interface PageHeaderProps extends React.ComponentPropsWithoutRef<'header'> {}
interface PageHeaderTitleProps extends React.ComponentPropsWithoutRef<'h1'> {}
interface PageHeaderActionsProps extends React.ComponentPropsWithoutRef<'div'> {}

const PageHeader = forwardRef<HTMLElement, PageHeaderProps>(
  ({ className, children, ...props }, ref) => (
    <header
      ref={ref}
      className={cn('mdt-flex mdt-items-center mdt-justify-between mdt-py-4', className)}
      {...props}
    >
      {children}
    </header>
  )
)
PageHeader.displayName = 'PageHeader'

const PageHeaderTitle = forwardRef<HTMLHeadingElement, PageHeaderTitleProps>(
  ({ className, ...props }, ref) => (
    <h1 ref={ref} className={cn('mdt-text-2xl mdt-font-semibold', className)} {...props} />
  )
)
PageHeaderTitle.displayName = 'PageHeaderTitle'

const PageHeaderActions = forwardRef<HTMLDivElement, PageHeaderActionsProps>(
  ({ className, ...props }, ref) => (
    <div ref={ref} className={cn('mdt-flex mdt-gap-2', className)} {...props} />
  )
)
PageHeaderActions.displayName = 'PageHeaderActions'

// Usage:
<PageHeader>
  <PageHeaderTitle>Users</PageHeaderTitle>
  <PageHeaderActions>
    <Button>Add User</Button>
  </PageHeaderActions>
</PageHeader>
```

## Pattern 4: Controlled + Uncontrolled Support

```typescript
import { useState, useCallback } from 'react'

interface TogglePanelProps {
  open?: boolean           // Controlled
  defaultOpen?: boolean    // Uncontrolled
  onOpenChange?: (open: boolean) => void
  children: ReactNode
}

const TogglePanel = forwardRef<HTMLDivElement, TogglePanelProps>(
  ({ open: controlledOpen, defaultOpen = false, onOpenChange, children, ...props }, ref) => {
    const [uncontrolledOpen, setUncontrolledOpen] = useState(defaultOpen)

    const isControlled = controlledOpen !== undefined
    const isOpen = isControlled ? controlledOpen : uncontrolledOpen

    const handleToggle = useCallback(() => {
      const next = !isOpen
      if (!isControlled) {
        setUncontrolledOpen(next)
      }
      onOpenChange?.(next)
    }, [isOpen, isControlled, onOpenChange])

    return (
      <div ref={ref} {...props}>
        <button onClick={handleToggle}>Toggle</button>
        {isOpen && children}
      </div>
    )
  }
)
TogglePanel.displayName = 'TogglePanel'
```

## Pattern 5: Error Boundary

```typescript
import { Component, type ReactNode, type ErrorInfo } from 'react'

interface ErrorBoundaryProps {
  fallback: ReactNode | ((error: Error) => ReactNode)
  onError?: (error: Error, info: ErrorInfo) => void
  children: ReactNode
}

interface ErrorBoundaryState {
  error: Error | null
}

class ErrorBoundary extends Component<ErrorBoundaryProps, ErrorBoundaryState> {
  state: ErrorBoundaryState = { error: null }

  static getDerivedStateFromError(error: Error): ErrorBoundaryState {
    return { error }
  }

  componentDidCatch(error: Error, info: ErrorInfo): void {
    this.props.onError?.(error, info)
  }

  render(): ReactNode {
    const { error } = this.state
    if (error) {
      return typeof this.props.fallback === 'function'
        ? this.props.fallback(error)
        : this.props.fallback
    }
    return this.props.children
  }
}
```

## Pattern 6: Lazy Loading with Suspense

```typescript
import { lazy, Suspense } from 'react'
import { Skeleton } from 'motadata-react-library'

// Lazy load page components
const UserListPage = lazy(() => import('./features/users/pages/UserListPage'))

// Always wrap with Suspense + Skeleton fallback
<Suspense fallback={<PageSkeleton />}>
  <UserListPage />
</Suspense>
```

## Pattern 7: Performance — memo, useMemo, useCallback

```typescript
import { memo, useMemo, useCallback } from 'react'

// memo: Prevent re-renders when props haven't changed
const UserRow = memo(function UserRow({ user, onSelect }: UserRowProps) {
  return (
    <TableRow onClick={() => onSelect(user.id)}>
      <TableCell>{user.name}</TableCell>
    </TableRow>
  )
})

// useMemo: Cache expensive computations
const sortedUsers = useMemo(
  () => users.slice().sort((a, b) => a.name.localeCompare(b.name)),
  [users]
)

// useCallback: Stable function references for child components
const handleSelect = useCallback((id: string) => {
  dispatch(selectUser(id))
}, [dispatch])
```

### When NOT to use memo/useMemo/useCallback

- Components that always receive new props
- Trivial computations (string concatenation, simple conditionals)
- Functions that are only used in the same component (not passed down)
- Components with no children or lightweight renders

## Pattern 8: Polymorphic Component with `as` Prop

```typescript
type PolymorphicProps<E extends React.ElementType> = {
  as?: E
} & Omit<React.ComponentPropsWithoutRef<E>, 'as'>

function Text<E extends React.ElementType = 'p'>({
  as,
  className,
  ...props
}: PolymorphicProps<E>) {
  const Component = as || 'p'
  return <Component className={cn('mdt-text-foreground', className)} {...props} />
}
```

## Anti-Patterns (NEVER Do These)

```typescript
// NEVER: Inline object/array creation in JSX (causes re-renders)
<Component style={{ color: 'red' }} />           // BAD
<Component options={[1, 2, 3]} />                 // BAD

// NEVER: Import * (breaks tree-shaking)
import * as Components from 'motadata-react-library'  // BAD

// NEVER: String concatenation for classes
className={`mdt-p-4 ${active ? 'mdt-bg-primary' : ''}`}  // BAD — use cn()

// NEVER: Missing cleanup in effects
useEffect(() => {
  const handler = () => {}
  window.addEventListener('resize', handler)
  // BAD — no cleanup return
}, [])

// NEVER: Direct DOM manipulation
document.getElementById('root').style.display = 'none'  // BAD

// NEVER: Prop drilling beyond 2 levels — use context or composition
```

## Component Size Rules

- Max 400 lines per component file
- Max 50 lines per function/method
- If a component has more than 5 props that control rendering, split into sub-components
- If JSX return is more than 80 lines, extract sections into child components

## Common Mistakes

1. **Missing `forwardRef` or `displayName`** — Every component MUST use `forwardRef` and set `displayName`. Without `forwardRef`, parent components cannot attach refs. Without `displayName`, React DevTools shows "Anonymous" making debugging impossible.

2. **Inline object/array creation in JSX** — `<Component style={{ color: 'red' }} />` creates a new object on every render, causing unnecessary child re-renders even with `memo`. Extract to constants or `useMemo`.

3. **Using string interpolation for className** — `` className={`mdt-p-4 ${active ? 'mdt-bg-primary' : ''}`} `` doesn't handle class conflicts. Always use `cn()` from `motadata-react-library` which uses `clsx` + `tailwind-merge` to resolve conflicts correctly.

4. **Prop drilling beyond 2 levels** — Passing props through 3+ component levels creates tight coupling and maintenance burden. Use React Context or component composition (children/render props) instead.

5. **Missing cleanup in `useEffect`** — Event listeners, subscriptions, and timers added in `useEffect` must be cleaned up in the return function. Missing cleanup causes memory leaks and "state update on unmounted component" warnings.
