---
name: vitest-rtl-patterns
description: Vitest + React Testing Library patterns for the Motadata frontend. Covers test setup, component rendering with providers, user event simulation, async assertions, mock patterns for hooks/services/API, accessibility testing with axe-core, snapshot testing, coverage configuration, and test naming conventions. Use when generating unit and integration tests for React components.
---

# Vitest + React Testing Library Patterns

Unit and integration testing for all React components and utilities.

## When to Activate

- When creating test files in `*.test.tsx` or `*.test.ts`
- When testing React components with user interactions
- When mocking API hooks, services, or browser APIs
- When running accessibility checks with axe-core
- When configuring Vitest for the project
- Used by: frontend-test-generator, component-generator, page-generator

## Vitest Configuration

```typescript
// vite.config.ts (test section)
import { defineConfig } from 'vite'
import react from '@vitejs/plugin-react'

export default defineConfig({
  plugins: [react()],
  test: {
    globals: true,
    environment: 'jsdom',
    setupFiles: ['./src/frontend/test/setup.ts'],
    include: ['src/**/*.test.{ts,tsx}'],
    coverage: {
      provider: 'v8',
      reporter: ['text', 'lcov', 'html'],
      include: ['src/frontend/**/*.{ts,tsx}'],
      exclude: [
        'src/frontend/**/*.test.{ts,tsx}',
        'src/frontend/**/*.stories.{ts,tsx}',
        'src/frontend/test/**',
        'src/frontend/types/**',
      ],
      thresholds: {
        branches: 85,
        functions: 85,
        lines: 85,
        statements: 85,
      },
    },
    css: false,  // Skip CSS processing in tests
  },
})
```

### Test Setup File

```typescript
// src/frontend/test/setup.ts
import '@testing-library/jest-dom/vitest'
import { cleanup } from '@testing-library/react'
import { afterEach } from 'vitest'

// Auto cleanup after each test
afterEach(() => {
  cleanup()
})

// Mock matchMedia (not available in jsdom)
Object.defineProperty(window, 'matchMedia', {
  writable: true,
  value: vi.fn().mockImplementation((query: string) => ({
    matches: false,
    media: query,
    onchange: null,
    addListener: vi.fn(),
    removeListener: vi.fn(),
    addEventListener: vi.fn(),
    removeEventListener: vi.fn(),
    dispatchEvent: vi.fn(),
  })),
})
```

## Test File Naming

```text
Component:  EmailForm.test.tsx        (same directory as component)
Hook:       useAuth.test.ts           (same directory as hook)
Utility:    emailValidation.test.ts   (same directory as util)
Service:    authService.test.ts       (same directory as service)
```

## Test Naming Convention

```typescript
describe('EmailForm', () => {
  // Pattern: it('should <expected behavior> when <condition>')
  it('should render email input and submit button', () => {})
  it('should show validation error when email is empty', () => {})
  it('should call onSubmitEmail with trimmed lowercase email', () => {})
  it('should disable submit button when isLoading is true', () => {})
})
```

## Render Helper with Providers

```typescript
// src/frontend/test/render.tsx
import { render, type RenderOptions } from '@testing-library/react'
import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { Provider as ReduxProvider } from 'react-redux'
import { MemoryRouter, type MemoryRouterProps } from 'react-router-dom'
import { configureStore, type EnhancedStore } from '@reduxjs/toolkit'
import type { RootState } from '@/store/store'
import type { ReactNode } from 'react'

interface CustomRenderOptions extends Omit<RenderOptions, 'wrapper'> {
  preloadedState?: Partial<RootState>
  store?: EnhancedStore
  routerProps?: MemoryRouterProps
}

function createTestQueryClient(): QueryClient {
  return new QueryClient({
    defaultOptions: {
      queries: { retry: false, gcTime: 0 },
      mutations: { retry: false },
    },
  })
}

function renderWithProviders(
  ui: ReactNode,
  {
    preloadedState = {},
    store = configureStore({
      reducer: {
        /* import actual reducers */
      },
      preloadedState: preloadedState as RootState,
    }),
    routerProps = { initialEntries: ['/'] },
    ...renderOptions
  }: CustomRenderOptions = {}
) {
  const queryClient = createTestQueryClient()

  function Wrapper({ children }: { children: ReactNode }) {
    return (
      <QueryClientProvider client={queryClient}>
        <ReduxProvider store={store}>
          <MemoryRouter {...routerProps}>{children}</MemoryRouter>
        </ReduxProvider>
      </QueryClientProvider>
    )
  }

  return {
    ...render(ui, { wrapper: Wrapper, ...renderOptions }),
    store,
    queryClient,
  }
}

export { renderWithProviders, createTestQueryClient }
```

## Component Testing Patterns

### Basic Component Test

```typescript
import { screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { renderWithProviders } from '@/test/render'
import { EmailForm } from './EmailForm'

describe('EmailForm', () => {
  const defaultProps = {
    onSubmitEmail: vi.fn(),
    isLoading: false,
  }

  it('should render email input and submit button', () => {
    renderWithProviders(<EmailForm {...defaultProps} />)

    expect(screen.getByPlaceholderText('Enter your email')).toBeInTheDocument()
    expect(screen.getByRole('button', { name: /continue/i })).toBeInTheDocument()
  })

  it('should show validation error when submitting empty email', async () => {
    const user = userEvent.setup()
    renderWithProviders(<EmailForm {...defaultProps} />)

    await user.click(screen.getByRole('button', { name: /continue/i }))

    expect(await screen.findByRole('alert')).toHaveTextContent('Email is required')
    expect(defaultProps.onSubmitEmail).not.toHaveBeenCalled()
  })

  it('should call onSubmitEmail with valid email', async () => {
    const user = userEvent.setup()
    renderWithProviders(<EmailForm {...defaultProps} />)

    await user.type(screen.getByPlaceholderText('Enter your email'), 'Test@Example.COM')
    await user.click(screen.getByRole('button', { name: /continue/i }))

    expect(defaultProps.onSubmitEmail).toHaveBeenCalledWith({
      email: 'test@example.com',  // trimmed + lowercased by Zod
    })
  })

  it('should disable inputs and button when isLoading', () => {
    renderWithProviders(<EmailForm {...defaultProps} isLoading />)

    expect(screen.getByPlaceholderText('Enter your email')).toBeDisabled()
    expect(screen.getByRole('button')).toBeDisabled()
    expect(screen.getByRole('button')).toHaveTextContent('Submitting...')
  })
})
```

### Testing Async Operations

```typescript
import { screen, waitFor } from '@testing-library/react'
import userEvent from '@testing-library/user-event'

it('should show loading state during submission', async () => {
  const user = userEvent.setup()
  const onSubmit = vi.fn(() => new Promise((resolve) => setTimeout(resolve, 100)))

  renderWithProviders(<CreateUserForm onSubmit={onSubmit} />)

  await user.type(screen.getByLabelText('Name'), 'John Doe')
  await user.type(screen.getByLabelText('Email'), 'john@example.com')
  await user.click(screen.getByRole('button', { name: /create/i }))

  expect(screen.getByRole('button')).toBeDisabled()

  await waitFor(() => {
    expect(screen.getByRole('button')).toBeEnabled()
  })
})
```

## Mocking Patterns

### Mock TanStack Query Hook

```typescript
import { vi } from 'vitest'

// Mock the entire service module
vi.mock('@/features/users/services/useUser', () => ({
  useUser: vi.fn(),
}))

import { useUser } from '@/features/users/services/useUser'

const mockUseUser = vi.mocked(useUser)

describe('UserDetailPage', () => {
  it('should render user name when data loads', () => {
    mockUseUser.mockReturnValue({
      data: { id: 'u-1', name: 'John', email: 'john@test.com' },
      isLoading: false,
      isError: false,
      error: null,
    } as ReturnType<typeof useUser>)

    renderWithProviders(<UserDetailPage />, {
      routerProps: { initialEntries: ['/users/u-1'] },
    })

    expect(screen.getByText('John')).toBeInTheDocument()
  })

  it('should show skeleton when loading', () => {
    mockUseUser.mockReturnValue({
      data: undefined,
      isLoading: true,
      isError: false,
      error: null,
    } as ReturnType<typeof useUser>)

    renderWithProviders(<UserDetailPage />, {
      routerProps: { initialEntries: ['/users/u-1'] },
    })

    expect(screen.getByTestId('user-skeleton')).toBeInTheDocument()
  })
})
```

### Mock API Client

```typescript
vi.mock('@/services/api-client', () => ({
  apiClient: {
    get: vi.fn(),
    post: vi.fn(),
    put: vi.fn(),
    delete: vi.fn(),
  },
}))

import { apiClient } from '@/services/api-client'
const mockApiClient = vi.mocked(apiClient)

it('should fetch user data', async () => {
  mockApiClient.get.mockResolvedValue({
    data: { data: { id: 'u-1', name: 'John' } },
  })

  // ... test
})
```

### Mock Navigation

```typescript
const mockNavigate = vi.fn()
vi.mock('react-router-dom', async () => {
  const actual = await vi.importActual('react-router-dom')
  return { ...actual, useNavigate: () => mockNavigate }
})

it('should navigate to user detail on row click', async () => {
  // ... trigger click
  expect(mockNavigate).toHaveBeenCalledWith('/users/u-1')
})
```

## Accessibility Testing with axe-core

```typescript
import { axe, toHaveNoViolations } from 'jest-axe'

expect.extend(toHaveNoViolations)

it('should have no accessibility violations', async () => {
  const { container } = renderWithProviders(<EmailForm {...defaultProps} />)
  const results = await axe(container)
  expect(results).toHaveNoViolations()
})

// Test specific WCAG criteria
it('should have no accessibility violations at WCAG AA level', async () => {
  const { container } = renderWithProviders(<LoginPage />)
  const results = await axe(container, {
    runOnly: {
      type: 'tag',
      values: ['wcag2a', 'wcag2aa'],
    },
  })
  expect(results).toHaveNoViolations()
})
```

## Testing Redux State

```typescript
it('should toggle sidebar when button is clicked', async () => {
  const user = userEvent.setup()
  const { store } = renderWithProviders(<SidebarToggle />, {
    preloadedState: { sidebar: { isOpen: true, activeGroup: null } },
  })

  await user.click(screen.getByRole('button', { name: /close sidebar/i }))

  expect(store.getState().sidebar.isOpen).toBe(false)
})
```

## Test Organization Rules

- One `describe` block per component/function
- Group related tests with nested `describe` blocks
- Test user-visible behavior, not implementation details
- Prefer `getByRole`, `getByLabelText`, `getByText` over `getByTestId`
- Use `findBy*` (async) for elements that appear after state changes
- Use `queryBy*` to assert element absence
- Every test must be independent — no shared mutable state

## Coverage Target

- 85%+ branch coverage per component
- Every exported function must have at least one test
- Test both success and error paths
- Test edge cases: empty input, max length, special characters

## Anti-Patterns

```typescript
// NEVER: Test implementation details
expect(component.state.isOpen).toBe(true)  // BAD — test visible behavior

// NEVER: Use getByTestId as first choice
screen.getByTestId('submit-btn')  // BAD — use getByRole('button', { name: ... })

// NEVER: Use act() manually when userEvent handles it
await act(() => { fireEvent.click(button) })  // BAD
await user.click(button)  // GOOD — userEvent wraps in act()

// NEVER: Test CSS classes directly
expect(element).toHaveClass('mdt-bg-primary')  // BAD — brittle
expect(element).toBeVisible()  // GOOD — test behavior

// NEVER: Share mutable state between tests
let wrapper: RenderResult  // BAD — define in each test
// GOOD: Call renderWithProviders() in each it() block

// NEVER: Skip cleanup
// GOOD: setup.ts handles afterEach(cleanup) automatically

// NEVER: Use setTimeout in tests
await new Promise(r => setTimeout(r, 1000))  // BAD
await waitFor(() => expect(...))  // GOOD — waitFor handles timing
```

## Common Mistakes

1. **Using `getByTestId` as first choice** — `data-testid` is a last resort. Prefer accessible queries in this order: `getByRole` > `getByLabelText` > `getByPlaceholderText` > `getByText` > `getByTestId`. Accessible queries also verify that components are screen-reader friendly.

2. **Testing implementation details** — Never test component state, CSS classes, or internal method calls. Test what the user sees and does: rendered text, button clicks, form submissions. Implementation-detail tests break on refactors without catching real bugs.

3. **Sharing mutable state between tests** — Declaring `let wrapper` at the `describe` level and reusing it across `it()` blocks causes test coupling. Each test must call `renderWithProviders()` independently to ensure isolation.

4. **Using `setTimeout` instead of `waitFor`** — `await new Promise(r => setTimeout(r, 1000))` creates flaky, slow tests. Use `waitFor(() => expect(...))` which polls until the assertion passes, making tests both faster and more reliable.

5. **Forgetting to create a fresh QueryClient per test** — Reusing a shared `QueryClient` across tests causes cache leakage between tests. The `createTestQueryClient()` helper creates a fresh client with `retry: false` and `gcTime: 0` for each test.
