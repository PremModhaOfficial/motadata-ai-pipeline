---
name: frontend-page-assembly
description: Incremental page building pattern for React + TypeScript SaaS pages. Prevents stub pages by enforcing a 6-step sequential assembly process — API hooks first, then library component composition, then forms, then i18n, then states, then test verification. Each step is independently verifiable. Must use when implementing any frontend page during Wave 2B story TDD.
---

# Frontend Page Assembly — Incremental Build Pattern

Teaches frontend agents to build pages **incrementally in 6 verifiable steps** rather than attempting to generate a complete page in one pass. This is the primary pattern for preventing stub/placeholder pages.

## When to Activate

- When implementing any frontend page during Wave 2B GREEN phase
- When `page-generator`, `component-generator`, or `form-generator` produces a page from a story spec
- When a page needs API integration, forms, DuckDB queries, or library components
- Used by: page-generator, component-generator, form-generator, frontend-code-reviewer

## Why This Pattern Exists

In pipeline run `fbca0049`, all 22 frontend pages were stubs despite the backend being fully implemented. Root cause: agents attempted to generate complete pages in a single pass, ran out of effective context, and fell back to placeholder rendering. This skill enforces a sequential approach where each step produces verifiable output.

## The 6-Step Assembly Process

Every page MUST be built in this exact order. Each step is a checkpoint — verify it works before moving to the next.

### Step 1: Wire API Hooks (Data Layer First)

**Goal**: Page can fetch and display real data from the backend.

```tsx
// STEP 1: Import API hooks and verify data fetching
import { useUsers } from '@/features/users/services/users-api';
import { Skeleton } from 'motadata-react-library';

// [traces-to: US-FND-02.3.01]
export const UserManagementPage = forwardRef<HTMLDivElement>((_, ref) => {
  const { data, isLoading, error } = useUsers();

  if (isLoading) return <Skeleton className="mdt-h-96" />;
  if (error) return <div role="alert">{t('common.error')}</div>;

  // Temporary: just prove data loads
  return (
    <div ref={ref}>
      <pre>{JSON.stringify(data?.length)} users loaded</pre>
    </div>
  );
});
UserManagementPage.displayName = 'UserManagementPage';
```

**Checkpoint**: Run the page — does it fetch data and show a count? If yes, proceed.

**For listing pages (50+ records)**: Use `useDuckDB` hook instead:

```tsx
import { useDuckDB } from '@/hooks/useDuckDB';

const { data, isLoading } = useDuckDB('users_list', {
  tenantId,
  query: 'SELECT * FROM users_list WHERE tenant_id = ? ORDER BY created_at DESC',
  params: [tenantId],
});
```

**API hook source**: Read `docs/implementation/plan/api-route-manifest.json` (from Wave 2A-SYNC) for exact paths and methods. NEVER invent API paths.

### Step 2: Render Data with Library Components

**Goal**: Replace `<pre>` debug output with real library components.

```tsx
// STEP 2: Compose library components for data display
import { Button, Input, Table, Flex, Stack } from 'motadata-react-library';
import { PageHeader } from '@/components/common/PageHeader';
import { StatusBadge } from '@/components/common/StatusBadge';
import { EmptyState } from '@/components/common/EmptyState';

return (
  <Stack ref={ref} className="mdt-gap-6">
    <PageHeader
      title={t('users.title')}
      description={t('users.description')}
      actions={
        <Button variant="primary" onClick={() => navigate('/users/create')}>
          {t('users.createNew')}
        </Button>
      }
    />

    {data.length === 0 ? (
      <EmptyState title={t('users.empty')} />
    ) : (
      <Table>
        <Table.Header>
          <Table.Row>
            <Table.Head>{t('users.name')}</Table.Head>
            <Table.Head>{t('users.email')}</Table.Head>
            <Table.Head>{t('users.status')}</Table.Head>
          </Table.Row>
        </Table.Header>
        <Table.Body>
          {data.map((user) => (
            <Table.Row key={user.id}>
              <Table.Cell>{user.full_name}</Table.Cell>
              <Table.Cell>{user.email}</Table.Cell>
              <Table.Cell><StatusBadge status={user.status} /></Table.Cell>
            </Table.Row>
          ))}
        </Table.Body>
      </Table>
    )}
  </Stack>
);
```

**Library-first rule**: For EVERY UI element, check `/design-system` skill first:
- Need a button? → `<Button>` from library (NOT `<button>`)
- Need an input? → `<Input>` from library (NOT `<input>`)
- Need a table? → `<Table>` from library (NOT `<table>`)
- Need a dialog? → `<Dialog>` from library (NOT custom modal)
- Need a select? → `<Select>` from library (NOT `<select>`)
- Need a form wrapper? → `<Form>` from library

**Verify imports**: Read `lib/motadata-react-library/dist/index.d.ts` before writing ANY import.

**Checkpoint**: Does the page render data with styled library components? If yes, proceed.

### Step 3: Add Form Handling (React Hook Form + Zod)

**Goal**: Interactive forms with validation and API submission.

```tsx
// STEP 3: Add form with React Hook Form + Zod
import { useForm } from 'react-hook-form';
import { zodResolver } from '@hookform/resolvers/zod';
import { z } from 'zod';
import { Form, FormField, FormLabel, FormControl, FormMessage } from 'motadata-react-library';

const userSchema = z.object({
  full_name: z.string().min(1, t('validation.required')),
  email: z.string().email(t('validation.email')),
  status: z.enum(['active', 'inactive']),
});

type UserFormValues = z.infer<typeof userSchema>;

const form = useForm<UserFormValues>({
  resolver: zodResolver(userSchema),
  defaultValues: { full_name: '', email: '', status: 'active' },
});

const createUser = useCreateUser();

const onSubmit = (values: UserFormValues) => {
  createUser.mutate(values, {
    onSuccess: () => {
      toast.success(t('users.createSuccess'));
      navigate('/users');
    },
    onError: (error) => {
      toast.error(error.message);
    },
  });
};
```

**Form component pattern**:
```tsx
<Form form={form} onSubmit={form.handleSubmit(onSubmit)}>
  <FormField name="full_name" control={form.control} render={({ field }) => (
    <div>
      <FormLabel>{t('users.fullName')}</FormLabel>
      <FormControl><Input {...field} /></FormControl>
      <FormMessage />
    </div>
  )} />
  <Button type="submit" loading={createUser.isPending}>
    {t('common.save')}
  </Button>
</Form>
```

**Note**: Library does NOT export `FormItem` — use `<div>` wrapper. See `/library-sop` for known hallucinations.

**Checkpoint**: Can you fill the form, submit, and see the mutation fire? If yes, proceed.

### Step 4: Add i18n Translation Keys

**Goal**: All user-facing strings externalized to i18n.

```tsx
// STEP 4: Replace ALL hardcoded strings with t() calls
import { useTranslation } from 'react-i18next';

const { t } = useTranslation('users'); // Feature namespace

// WRONG: <h1>User Management</h1>
// RIGHT: <h1>{t('users.title')}</h1>

// WRONG: <Button>Create New User</Button>
// RIGHT: <Button>{t('users.createNew')}</Button>

// WRONG: placeholder="Search users..."
// RIGHT: placeholder={t('users.searchPlaceholder')}
```

**After adding t() calls**: Create/update translation files:
- `src/frontend/i18n/en/users.json`
- `src/frontend/i18n/hi/users.json`

Both files MUST have identical key structures. Hindi values can be placeholder text initially but MUST exist.

**Checkpoint**: Switch browser language to Hindi — does the page render Hindi text? If yes, proceed.

### Step 5: Add Loading, Error, and Empty States

**Goal**: Page handles all async states gracefully.

```tsx
// STEP 5: Complete state handling
import { Skeleton } from 'motadata-react-library';
import { ErrorBoundary } from '@/components/common/ErrorBoundary';
import { EmptyState } from '@/components/common/EmptyState';

// Loading state — Skeleton placeholder matching page layout
if (isLoading) {
  return (
    <Stack className="mdt-gap-6">
      <Skeleton className="mdt-h-10 mdt-w-64" />          {/* Title */}
      <Skeleton className="mdt-h-[400px] mdt-w-full" />    {/* Table */}
    </Stack>
  );
}

// Error state — meaningful message with retry
if (error) {
  return (
    <div role="alert" className="mdt-p-6 mdt-text-center">
      <p className="mdt-text-destructive">{t('common.loadError')}</p>
      <Button variant="secondary" onClick={() => refetch()}>
        {t('common.retry')}
      </Button>
    </div>
  );
}

// Empty state — helpful CTA
if (data.length === 0) {
  return (
    <EmptyState
      title={t('users.empty')}
      description={t('users.emptyDescription')}
      action={
        <Button onClick={() => navigate('/users/create')}>
          {t('users.createFirst')}
        </Button>
      }
    />
  );
}
```

**Checkpoint**: Disconnect API (stop backend) — does the page show error with retry? Clear data — does it show empty state? If yes, proceed.

### Step 6: Verify Tests Pass

**Goal**: Story tests (from RED phase) pass against the real implementation.

```bash
npx vitest run features/users/pages/UserManagementPage.test.tsx
```

The test file was created in the RED phase by `frontend-test-spec-generator`. Your implementation must make it pass. If it doesn't:
1. Read the test expectations carefully
2. Check which assertions fail
3. Fix the implementation (not the test) to match the story's acceptance criteria

**Final verification**:
```bash
npx vitest run                    # All tests (regression check)
npx tsc --noEmit                  # Type check
```

## Anti-Patterns (What Causes Stub Pages)

```tsx
// ANTI-PATTERN 1: Generating everything at once
// This overwhelms the agent context and produces stubs
export const UserManagementPage = () => {
  // 200 lines of hooks, forms, tables, modals, toasts...
  // Agent context exhausted → falls back to placeholder
};

// ANTI-PATTERN 2: Placeholder with TODO
export const UserManagementPage = () => {
  return <div>TODO: Implement user management</div>;
  // This is Wave 2AF scaffold output, NOT Wave 2B implementation
};

// ANTI-PATTERN 3: Raw HTML instead of library components
export const UserManagementPage = () => {
  return (
    <div>
      <table><tr><td>...</td></tr></table>  // WRONG — use library Table
      <button>Create</button>                // WRONG — use library Button
      <input placeholder="Search" />         // WRONG — use library Input
    </div>
  );
};

// ANTI-PATTERN 4: Inventing API paths
const response = await fetch('/api/v1/users');  // WRONG path prefix
// MUST read api-route-manifest.json for exact paths
const response = await apiClient.get('/v1/users');  // CORRECT
```

## Common Mistakes

1. **Skipping Step 1 (API hooks)** — Building UI before verifying data fetching works. The page looks complete but shows no real data. Always wire data first.

2. **Not reading api-route-manifest.json** — Inventing API paths (e.g., `/api/v1/users` when backend has `/v1/users`). The manifest is the single source of truth for all frontend API calls.

3. **Using raw HTML elements instead of library** — `<button>`, `<input>`, `<table>`, `<select>` instead of library `Button`, `Input`, `Table`, `Select`. The library provides consistent styling, accessibility, and dark mode support.

4. **Missing Hindi translations** — Adding `t()` calls but only creating `en/*.json`. Hindi files must exist with identical key structure.

5. **Generating 200+ line pages** — Pages over 200 lines should extract sections into child components. Step 2 naturally creates composition points (table → UserTable component, form → UserForm component).

6. **Not verifying library exports** — Importing `FormItem`, `Switch`, `Avatar` that don't exist. Always read `dist/index.d.ts` first. Use `MotadataSwitch` not `Switch`. Use `<div>` wrapper not `FormItem`.
