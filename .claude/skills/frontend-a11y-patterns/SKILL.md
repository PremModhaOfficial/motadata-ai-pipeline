---
name: frontend-a11y-patterns
description: Accessibility (a11y) patterns for the Motadata frontend. Covers WCAG 2.1 AA compliance, keyboard navigation, focus management, ARIA attributes, screen reader announcements, color contrast, form accessibility, live regions, skip links, and automated a11y testing. Use when generating or reviewing components for accessibility compliance.
---

# Frontend Accessibility Patterns

WCAG 2.1 AA compliance patterns for all Motadata frontend components.

## When to Activate

- When creating any interactive component
- When implementing focus management (modals, dropdowns, forms)
- When adding dynamic content updates (toasts, live data)
- When auditing components for WCAG compliance
- When writing a11y tests
- Used by: a11y-auditor, frontend-code-reviewer, component-generator

## Critical Rules

### Rule 1: Every Interactive Element Must Be Keyboard Accessible

```typescript
// Buttons — already accessible via <button>
<Button onClick={handleAction}>Save</Button>  // GOOD — focusable, Enter/Space triggers

// Clickable divs — NEVER use for actions
<div onClick={handleAction}>Save</div>  // BAD — not keyboard accessible
<button onClick={handleAction}>Save</button>  // GOOD

// Custom interactive — use proper role + keyboard handler
<div
  role="button"
  tabIndex={0}
  onClick={handleAction}
  onKeyDown={(e) => {
    if (e.key === 'Enter' || e.key === ' ') {
      e.preventDefault()
      handleAction()
    }
  }}
>
  Custom Action
</div>
```

### Rule 2: Form Fields Must Have Labels

```typescript
// GOOD — visible label
<label htmlFor="email">Email</label>
<Input id="email" {...register('email')} />

// GOOD — aria-label for icon-only inputs
<Input
  aria-label="Search users"
  placeholder="Search..."
  type="search"
/>

// GOOD — aria-labelledby for complex labels
<div id="role-label">
  User Role <span className="mdt-text-destructive">*</span>
</div>
<Select aria-labelledby="role-label" {...register('role')} />

// BAD — placeholder is NOT a label
<Input placeholder="Email" />  // Screen readers may not announce
```

### Rule 3: Error Messages Connected to Inputs

```typescript
<Input
  {...register('email')}
  aria-invalid={Boolean(errors.email)}
  aria-describedby={errors.email ? 'email-error' : undefined}
/>
{errors.email && (
  <p id="email-error" role="alert" className="mdt-text-sm mdt-text-destructive">
    {errors.email.message}
  </p>
)}
```

### Rule 4: Color Is Never the Only Indicator

```typescript
// BAD — only color indicates status
<span className="mdt-text-success">Active</span>

// GOOD — text + color + icon
<span className="mdt-text-success mdt-flex mdt-items-center mdt-gap-1">
  <CheckIcon aria-hidden="true" />
  Active
</span>
```

### Rule 5: Images Must Have Alt Text

```typescript
// Informative image
<img src={avatar} alt={`${user.name}'s profile photo`} />

// Decorative image
<img src={pattern} alt="" aria-hidden="true" />

// Icon within interactive element — hide icon, label the container
<Button aria-label="Close dialog">
  <CloseIcon aria-hidden="true" />
</Button>
```

## Focus Management

### Modal/Dialog Focus Trap

```typescript
// motadata-react-library's Dialog component handles this automatically.
// When creating custom overlays, follow this pattern:

function CustomOverlay({ isOpen, onClose, children }: OverlayProps) {
  const overlayRef = useRef<HTMLDivElement>(null)

  useEffect(() => {
    if (isOpen) {
      // Save previously focused element
      const previousFocus = document.activeElement as HTMLElement

      // Focus first focusable element in overlay
      const firstFocusable = overlayRef.current?.querySelector<HTMLElement>(
        'button, [href], input, select, textarea, [tabindex]:not([tabindex="-1"])'
      )
      firstFocusable?.focus()

      // Restore focus on close
      return () => {
        previousFocus?.focus()
      }
    }
  }, [isOpen])

  if (!isOpen) return null

  return (
    <div
      ref={overlayRef}
      role="dialog"
      aria-modal="true"
      aria-labelledby="overlay-title"
      onKeyDown={(e) => {
        if (e.key === 'Escape') onClose()
      }}
    >
      {children}
    </div>
  )
}
```

### Focus After Action

```typescript
// After deleting an item, move focus to a logical next element
function handleDelete(id: string) {
  deleteItem(id)
  // Focus the next item or the "no items" message
  const nextItem = document.querySelector('[data-next-focusable]') as HTMLElement
  nextItem?.focus()
}

// After form submission error, focus first error field
function handleSubmitError(errors: FieldErrors) {
  const firstErrorField = Object.keys(errors)[0]
  if (firstErrorField) {
    const element = document.querySelector(`[name="${firstErrorField}"]`) as HTMLElement
    element?.focus()
  }
}
```

## Live Regions (Dynamic Content)

### Toast/Notification Announcements

```typescript
// Polite — doesn't interrupt current speech
<div aria-live="polite" aria-atomic="true">
  {toast.message}
</div>

// Assertive — interrupts immediately (for errors)
<div aria-live="assertive" role="alert">
  {errorMessage}
</div>
```

### Loading State Announcements

```typescript
function DataTable({ isLoading, data }: TableProps) {
  return (
    <>
      <div aria-live="polite" className="mdt-sr-only">
        {isLoading ? 'Loading data...' : `${data.length} items loaded`}
      </div>
      {/* table content */}
    </>
  )
}
```

### Real-Time Update Announcements

```typescript
// Announce WebSocket updates to screen readers (debounced)
function useRealtimeAnnouncer() {
  const [message, setMessage] = useState('')

  const announce = useDebouncedCallback((text: string) => {
    setMessage(text)
    // Clear after announcement
    setTimeout(() => setMessage(''), 1000)
  }, 500)

  return {
    announcer: (
      <div aria-live="polite" aria-atomic="true" className="mdt-sr-only">
        {message}
      </div>
    ),
    announce,
  }
}
```

## Skip Link

```typescript
// src/frontend/components/common/SkipLink/SkipLink.tsx
function SkipLink() {
  return (
    <a
      href="#main-content"
      className={cn(
        'mdt-sr-only focus:mdt-not-sr-only',
        'focus:mdt-fixed focus:mdt-top-4 focus:mdt-left-4 focus:mdt-z-50',
        'focus:mdt-rounded-md focus:mdt-bg-primary focus:mdt-px-4 focus:mdt-py-2',
        'focus:mdt-text-primary-foreground'
      )}
    >
      Skip to main content
    </a>
  )
}

// In layout:
<body>
  <SkipLink />
  <header>...</header>
  <main id="main-content" tabIndex={-1}>...</main>
</body>
```

## Table Accessibility

```typescript
<Table>
  <caption className="mdt-sr-only">User list with name, email, role, and status</caption>
  <TableHeader>
    <TableRow>
      <TableHead scope="col">Name</TableHead>
      <TableHead scope="col" aria-sort={sortField === 'email' ? sortDirection : 'none'}>
        Email
      </TableHead>
      <TableHead scope="col">Role</TableHead>
      <TableHead scope="col">Status</TableHead>
      <TableHead scope="col">
        <span className="mdt-sr-only">Actions</span>
      </TableHead>
    </TableRow>
  </TableHeader>
</Table>
```

## ARIA Patterns Reference

| Pattern | Key ARIA Attributes |
| --- | --- |
| Dialog/Modal | `role="dialog"`, `aria-modal="true"`, `aria-labelledby` |
| Dropdown Menu | `role="menu"`, `role="menuitem"`, `aria-expanded` |
| Tabs | `role="tablist"`, `role="tab"`, `role="tabpanel"`, `aria-selected` |
| Accordion | `aria-expanded`, `aria-controls`, `role="region"` |
| Combobox | `role="combobox"`, `aria-expanded`, `aria-activedescendant` |
| Alert | `role="alert"`, `aria-live="assertive"` |
| Status | `role="status"`, `aria-live="polite"` |
| Progress | `role="progressbar"`, `aria-valuenow`, `aria-valuemin`, `aria-valuemax` |
| Toggle | `aria-pressed="true/false"` |

## Testing Checklist

For every component:
- [ ] Keyboard navigation works (Tab, Shift+Tab, Enter, Space, Escape, Arrow keys)
- [ ] Focus is visible on all interactive elements
- [ ] Focus order is logical (matches visual order)
- [ ] All form fields have accessible labels
- [ ] Error messages are connected via `aria-describedby`
- [ ] Dynamic content has `aria-live` announcements
- [ ] Color is not the only indicator
- [ ] Text meets 4.5:1 contrast ratio (AA)
- [ ] Interactive elements meet 3:1 contrast ratio
- [ ] axe-core reports zero violations

## Anti-Patterns

```typescript
// NEVER: Use tabIndex > 0
<div tabIndex={5}>  // BAD — disrupts natural tab order
<div tabIndex={0}>  // GOOD — adds to natural order
<div tabIndex={-1}> // GOOD — focusable programmatically only

// NEVER: Remove focus outline without replacement
*:focus { outline: none }  // BAD
// GOOD — use focus-visible for keyboard-only focus
'focus-visible:mdt-ring-2 focus-visible:mdt-ring-ring'

// NEVER: Use aria attributes to fix broken HTML semantics
<div role="button" aria-label="Save">  // Suspicious — use <button>

// NEVER: Add aria-label to non-interactive elements
<div aria-label="User info">  // BAD — divs don't get announced
<section aria-label="User info">  // OK — landmarks can have labels

// NEVER: Use display:none for screen-reader-only content
display: none  // BAD — hidden from screen readers too
// GOOD:
'mdt-sr-only'  // Visually hidden but announced by screen readers
```

## Common Mistakes

1. **Using clickable `<div>` instead of `<button>`** — Divs with `onClick` are not keyboard accessible, not focusable, and not announced as interactive by screen readers. Always use `<button>` for actions. If styling is the concern, use `variant="ghost"` on the Button component.

2. **Using `placeholder` as a label** — Placeholders disappear when the user types, leaving no visible label. Screen readers may not announce placeholders. Always provide a `<label>` or `aria-label` for every form field.

3. **Using `tabIndex` greater than 0** — `tabIndex={5}` forces elements into an unnatural focus order that confuses keyboard users. Only use `tabIndex={0}` (natural order) or `tabIndex={-1}` (programmatic focus only).

4. **Removing focus outline without replacement** — `outline: none` on `:focus` hides the focus indicator for keyboard users, violating WCAG 2.4.7. Use `:focus-visible` with a ring style instead, so only keyboard users see the indicator.

5. **Using `display: none` for screen-reader-only content** — `display: none` hides content from screen readers too. Use the `mdt-sr-only` class (visually hidden but still announced) for content that should only be available to assistive technology.
