---
name: react-router-patterns
description: React Router v7 patterns for the Motadata frontend. Covers route configuration with createBrowserRouter, lazy loading with React.lazy, layout routes, auth guards, nested routes, breadcrumbs, 404 handling, and navigation patterns. Use when generating router config, page layouts, or navigation components.
---

# React Router v7 Patterns

Routing configuration and navigation for the Motadata SaaS frontend.

## When to Activate

- When configuring the app router in `src/frontend/app/router.tsx`
- When creating layout routes (AuthLayout, DashboardLayout)
- When implementing auth guards and route protection
- When adding new pages/features with lazy loading
- When building breadcrumbs or navigation menus
- Used by: ui-architect, page-generator

## Router Configuration

```typescript
// src/frontend/app/router.tsx
import { createBrowserRouter, Navigate } from 'react-router-dom'
import { lazy, Suspense } from 'react'
import { Skeleton } from 'motadata-react-library'
import { AuthLayout } from '@/components/layouts/AuthLayout'
import { DashboardLayout } from '@/components/layouts/DashboardLayout'
import { AuthGuard } from '@/components/guards/AuthGuard'
import { GuestGuard } from '@/components/guards/GuestGuard'
import { NotFoundPage } from '@/components/common/NotFoundPage'

// Lazy-loaded page components
const EntryPage = lazy(() => import('@/features/auth/pages/EntryPage'))
const LoginPage = lazy(() => import('@/features/auth/pages/LoginPage'))
const DashboardPage = lazy(() => import('@/features/dashboard/pages/DashboardPage'))
const UsersListPage = lazy(() => import('@/features/users/pages/UsersListPage'))
const UserDetailPage = lazy(() => import('@/features/users/pages/UserDetailPage'))
const SettingsPage = lazy(() => import('@/features/settings/pages/SettingsPage'))

// Page loading fallback
function PageSkeleton() {
  return (
    <div className="mdt-flex mdt-flex-col mdt-gap-4 mdt-p-6">
      <Skeleton className="mdt-h-8 mdt-w-48" />
      <Skeleton className="mdt-h-64 mdt-w-full" />
    </div>
  )
}

function lazyPage(Component: React.LazyExoticComponent<React.ComponentType>) {
  return (
    <Suspense fallback={<PageSkeleton />}>
      <Component />
    </Suspense>
  )
}

const router = createBrowserRouter([
  // Guest routes (redirect to dashboard if already logged in)
  {
    element: <GuestGuard />,
    children: [
      {
        element: <AuthLayout />,
        children: [
          { path: '/auth/entry', element: lazyPage(EntryPage) },
          { path: '/auth/login', element: lazyPage(LoginPage) },
        ],
      },
    ],
  },

  // Protected routes (redirect to login if not authenticated)
  {
    element: <AuthGuard />,
    children: [
      {
        element: <DashboardLayout />,
        children: [
          { index: true, element: <Navigate to="/dashboard" replace /> },
          { path: '/dashboard', element: lazyPage(DashboardPage) },

          // Users feature
          { path: '/users', element: lazyPage(UsersListPage) },
          { path: '/users/:userId', element: lazyPage(UserDetailPage) },

          // Settings
          { path: '/settings', element: lazyPage(SettingsPage) },
        ],
      },
    ],
  },

  // 404 — catch all
  { path: '*', element: <NotFoundPage /> },
])

export { router }
```

## Auth Guard Pattern

```typescript
// src/frontend/components/guards/AuthGuard.tsx
import { Navigate, Outlet, useLocation } from 'react-router-dom'
import { useAuth } from '@/features/auth/hooks/useAuth'
import { Spinner } from 'motadata-react-library'

function AuthGuard() {
  const { isAuthenticated, isLoading } = useAuth()
  const location = useLocation()

  if (isLoading) {
    return (
      <div className="mdt-flex mdt-h-screen mdt-items-center mdt-justify-center">
        <Spinner size="lg" />
      </div>
    )
  }

  if (!isAuthenticated) {
    return <Navigate to="/auth/entry" state={{ from: location }} replace />
  }

  return <Outlet />
}

export { AuthGuard }
```

```typescript
// src/frontend/components/guards/GuestGuard.tsx
import { Navigate, Outlet } from 'react-router-dom'
import { useAuth } from '@/features/auth/hooks/useAuth'
import { Spinner } from 'motadata-react-library'

function GuestGuard() {
  const { isAuthenticated, isLoading } = useAuth()

  if (isLoading) {
    return (
      <div className="mdt-flex mdt-h-screen mdt-items-center mdt-justify-center">
        <Spinner size="lg" />
      </div>
    )
  }

  if (isAuthenticated) {
    return <Navigate to="/dashboard" replace />
  }

  return <Outlet />
}

export { GuestGuard }
```

## Layout Route Pattern

```typescript
// src/frontend/components/layouts/DashboardLayout/DashboardLayout.tsx
import { forwardRef } from 'react'
import { Outlet } from 'react-router-dom'
import { cn } from 'motadata-react-library'
import { Sidebar } from '@/features/layout/components/Sidebar'
import { TopBar } from '@/features/layout/components/TopBar'
import { useAppSelector } from '@/store/hooks'
import { selectIsSidebarOpen } from '@/features/layout/store'

interface DashboardLayoutProps extends React.ComponentPropsWithoutRef<'div'> {}

const DashboardLayout = forwardRef<HTMLDivElement, DashboardLayoutProps>(
  ({ className, ...props }, ref) => {
    const isSidebarOpen = useAppSelector(selectIsSidebarOpen)

    return (
      <div ref={ref} className={cn('mdt-flex mdt-h-screen', className)} {...props}>
        <Sidebar />
        <div
          className={cn(
            'mdt-flex mdt-flex-1 mdt-flex-col mdt-overflow-hidden mdt-transition-all',
            isSidebarOpen ? 'mdt-ml-64' : 'mdt-ml-16'
          )}
        >
          <TopBar />
          <main className="mdt-flex-1 mdt-overflow-auto mdt-p-6">
            <Outlet />
          </main>
        </div>
      </div>
    )
  }
)
DashboardLayout.displayName = 'DashboardLayout'

export { DashboardLayout }
```

## Route Parameter Access

```typescript
// src/frontend/features/users/pages/UserDetailPage/UserDetailPage.tsx
import { useParams, useNavigate } from 'react-router-dom'
import { useUser } from '../../services/useUser'

function UserDetailPage() {
  const { userId } = useParams<{ userId: string }>()
  const navigate = useNavigate()

  if (!userId) {
    navigate('/users', { replace: true })
    return null
  }

  const { data: user, isLoading, isError } = useUser({ userId })

  // ... render user detail
}

export default UserDetailPage
```

## Navigation Patterns

```typescript
import { useNavigate, Link } from 'react-router-dom'

// Programmatic navigation
function CreateUserButton() {
  const navigate = useNavigate()

  const handleCreate = async () => {
    const user = await createUser(data)
    navigate(`/users/${user.id}`)
  }
}

// Link component (preferred for static navigation)
<Link to="/users" className="mdt-text-primary hover:mdt-underline">
  View all users
</Link>

// Navigate with state (e.g., redirect after login)
navigate('/auth/login', { state: { from: location } })

// Read state on destination
const location = useLocation()
const from = (location.state as { from?: Location })?.from?.pathname ?? '/dashboard'
```

## Breadcrumb Pattern

```typescript
// src/frontend/hooks/useBreadcrumbs.ts
import { useMatches, type UIMatch } from 'react-router-dom'

interface BreadcrumbHandle {
  breadcrumb: string | ((data: unknown) => string)
}

function useBreadcrumbs(): Array<{ label: string; path: string }> {
  const matches = useMatches() as UIMatch<unknown, BreadcrumbHandle>[]

  return matches
    .filter((match) => match.handle?.breadcrumb)
    .map((match) => ({
      label:
        typeof match.handle.breadcrumb === 'function'
          ? match.handle.breadcrumb(match.data)
          : match.handle.breadcrumb,
      path: match.pathname,
    }))
}

// Route config with handles:
{
  path: '/users/:userId',
  element: lazyPage(UserDetailPage),
  handle: {
    breadcrumb: (data: User) => data?.name ?? 'User',
  },
}
```

## 404 Page

```typescript
// src/frontend/components/common/NotFoundPage/NotFoundPage.tsx
import { Link } from 'react-router-dom'
import { Button } from 'motadata-react-library'

function NotFoundPage() {
  return (
    <div className="mdt-flex mdt-h-screen mdt-flex-col mdt-items-center mdt-justify-center mdt-gap-4">
      <h1 className="mdt-text-4xl mdt-font-bold mdt-text-foreground">404</h1>
      <p className="mdt-text-muted-foreground">Page not found</p>
      <Button asChild>
        <Link to="/dashboard">Go to Dashboard</Link>
      </Button>
    </div>
  )
}

export { NotFoundPage }
```

## Route Organization Convention

```text
/auth/entry           → EntryPage (email entry)
/auth/login           → LoginPage (password entry)
/auth/forgot-password → ForgotPasswordPage

/dashboard            → DashboardPage (overview)

/users                → UsersListPage (DuckDB listing)
/users/:userId        → UserDetailPage (TanStack Query)
/users/new            → CreateUserPage (form)

/settings             → SettingsPage
/settings/profile     → ProfileSettingsPage
/settings/security    → SecuritySettingsPage
```

## Anti-Patterns

```typescript
// NEVER: Import pages directly (breaks code splitting)
import { UsersListPage } from '@/features/users/pages/UsersListPage'
// GOOD:
const UsersListPage = lazy(() => import('@/features/users/pages/UsersListPage'))

// NEVER: Use window.location for navigation
window.location.href = '/users'  // BAD — full page reload
// GOOD:
navigate('/users')

// NEVER: Nest guards manually in every page
function UsersPage() {
  const { isAuthenticated } = useAuth()
  if (!isAuthenticated) return <Navigate to="/login" />  // BAD
}
// GOOD: Use guard at route level (AuthGuard wrapping layout)

// NEVER: Hardcode paths in multiple places
navigate('/users/' + userId)  // BAD — scattered strings
// GOOD: Create path helper functions if paths become complex

// NEVER: Forget Suspense wrapper for lazy components
<Route element={<LazyPage />} />  // BAD — no Suspense fallback
// GOOD:
<Route element={lazyPage(LazyPage)} />

// NEVER: Use default exports for non-page components
// Only pages use default export (required by React.lazy)
// All other components use named exports
```

## Common Mistakes

1. **Importing page components directly** — `import { UsersListPage } from '...'` bundles the page into the main chunk, defeating code splitting. Always use `const UsersListPage = lazy(() => import('...'))` for page components.

2. **Using `window.location` for navigation** — `window.location.href = '/users'` causes a full page reload, losing all React state and DuckDB data. Use `useNavigate()` from React Router for SPA navigation.

3. **Nesting auth guards inside individual pages** — Checking `isAuthenticated` in every page component is redundant and error-prone. Use `AuthGuard` at the route layout level so all child routes are automatically protected.

4. **Forgetting Suspense wrapper for lazy components** — `React.lazy` requires a `<Suspense>` boundary with a fallback. Without it, the app crashes when the lazy chunk is loading. Always use the `lazyPage()` helper that wraps with Suspense + Skeleton.

5. **Hardcoding route paths in multiple places** — Scattering string paths like `'/users/' + userId` across components makes refactoring routes error-prone. If paths become complex, create a path helper module to centralize route definitions.
