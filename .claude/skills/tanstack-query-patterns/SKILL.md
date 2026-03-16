---
name: tanstack-query-patterns
description: TanStack Query v5 patterns for the Motadata frontend. Covers QueryClient configuration, query and mutation hooks with TypeScript generics, cache invalidation strategies, optimistic updates, error/loading states, prefetching, infinite queries, and integration with the DuckDB data layer. Use when generating API hooks, service files, or any server-state management code.
---

# TanStack Query v5 Patterns

Server-state management for simple CRUD operations and initial data fetching.

## When to Activate

- When creating API service hooks in `src/frontend/features/<feature>/services/`
- When implementing CRUD operations (create, read, update, delete)
- When fetching initial data for DuckDB listing pages
- When handling loading/error states for data fetching
- When implementing optimistic updates for mutations
- Used by: api-hook-generator, page-generator, form-generator

## Data Layer Boundary (CRITICAL)

TanStack Query is used for:
- Simple CRUD (single record fetch, create, update, delete)
- Initial full dataset fetch for DuckDB listing pages
- Settings and config fetches

TanStack Query is NOT used for:
- Client-side sort/filter/search on listings (use DuckDB)
- Real-time data (use WebSocket → DuckDB)
- UI state (use Redux Toolkit)

## QueryClient Configuration

```typescript
// src/frontend/app/query-client.ts
import { QueryClient, type DefaultOptions } from '@tanstack/react-query'

const defaultOptions: DefaultOptions = {
  queries: {
    staleTime: 5 * 60 * 1000,        // 5 minutes
    gcTime: 10 * 60 * 1000,          // 10 minutes (garbage collection)
    retry: 2,
    retryDelay: (attemptIndex) => Math.min(1000 * 2 ** attemptIndex, 10_000),
    refetchOnWindowFocus: false,      // DuckDB handles freshness for listings
    refetchOnReconnect: true,
  },
  mutations: {
    retry: 1,
  },
}

function createQueryClient(): QueryClient {
  return new QueryClient({ defaultOptions })
}

export { createQueryClient }
```

### Provider Setup

```typescript
// src/frontend/app/providers/QueryProvider.tsx
import { QueryClientProvider } from '@tanstack/react-query'
import { ReactQueryDevtools } from '@tanstack/react-query-devtools'
import { createQueryClient } from '../query-client'
import { useRef, type ReactNode } from 'react'

function QueryProvider({ children }: { children: ReactNode }) {
  const clientRef = useRef(createQueryClient())

  return (
    <QueryClientProvider client={clientRef.current}>
      {children}
      {import.meta.env.DEV && <ReactQueryDevtools initialIsOpen={false} />}
    </QueryClientProvider>
  )
}

export { QueryProvider }
```

## Query Key Convention

```typescript
// src/frontend/features/<feature>/services/keys.ts

// Key factory pattern — consistent, invalidatable
const userKeys = {
  all:     ['users'] as const,
  lists:   () => [...userKeys.all, 'list'] as const,
  list:    (filters: UserFilters) => [...userKeys.lists(), filters] as const,
  details: () => [...userKeys.all, 'detail'] as const,
  detail:  (id: string) => [...userKeys.details(), id] as const,
} as const

// Usage:
// queryClient.invalidateQueries({ queryKey: userKeys.all })       → invalidates everything
// queryClient.invalidateQueries({ queryKey: userKeys.lists() })   → invalidates all lists
// queryClient.invalidateQueries({ queryKey: userKeys.detail(id) }) → invalidates one detail
```

### Naming Convention

```text
{resource}Keys.all       → ['users']
{resource}Keys.lists()   → ['users', 'list']
{resource}Keys.list(f)   → ['users', 'list', { status: 'active' }]
{resource}Keys.details() → ['users', 'detail']
{resource}Keys.detail(id)→ ['users', 'detail', 'u-123']
```

## Query Hook Pattern

### Single Record Fetch

```typescript
// src/frontend/features/users/services/useUser.ts
import { useQuery, type UseQueryOptions } from '@tanstack/react-query'
import { apiClient } from '@/services/api-client'
import { userKeys } from './keys'
import type { User } from '../types'

interface UseUserOptions {
  userId: string
  enabled?: boolean
}

function useUser({ userId, enabled = true }: UseUserOptions) {
  return useQuery({
    queryKey: userKeys.detail(userId),
    queryFn: async (): Promise<User> => {
      const response = await apiClient.get<{ data: User }>(`/api/v1/users/${userId}`)
      return response.data.data
    },
    enabled: enabled && Boolean(userId),
  })
}

export { useUser }
```

### Initial Fetch for DuckDB (Listing Page)

```typescript
// src/frontend/features/users/services/useUsersInitialFetch.ts
import { useQuery } from '@tanstack/react-query'
import { apiClient } from '@/services/api-client'
import { userKeys } from './keys'
import type { User } from '../types'

interface FullDatasetResponse {
  data: readonly User[]
  version: number
  timestamp: string
}

/**
 * Fetches the full user dataset for DuckDB initial load.
 * This query runs ONCE on mount, then DuckDB + WebSocket handle freshness.
 */
function useUsersFullFetch(tenantId: string) {
  return useQuery({
    queryKey: [...userKeys.lists(), 'full', tenantId],
    queryFn: async (): Promise<FullDatasetResponse> => {
      const response = await apiClient.get<FullDatasetResponse>(
        '/api/v1/users',
        { params: { full: true } }
      )
      return response.data
    },
    staleTime: Infinity,          // DuckDB manages freshness, not TanStack
    gcTime: 0,                    // Don't cache in memory — data lives in DuckDB
    refetchOnWindowFocus: false,
    refetchOnReconnect: false,
  })
}

export { useUsersFullFetch }
```

## Mutation Pattern

### Basic Mutation with Cache Invalidation

```typescript
// src/frontend/features/users/services/useCreateUser.ts
import { useMutation, useQueryClient } from '@tanstack/react-query'
import { apiClient } from '@/services/api-client'
import { userKeys } from './keys'
import type { CreateUserPayload, User } from '../types'

function useCreateUser() {
  const queryClient = useQueryClient()

  return useMutation({
    mutationFn: async (payload: CreateUserPayload): Promise<User> => {
      const response = await apiClient.post<{ data: User }>('/api/v1/users', payload)
      return response.data.data
    },
    onSuccess: () => {
      // Invalidate list queries so detail pages refresh
      queryClient.invalidateQueries({ queryKey: userKeys.lists() })
      // Note: DuckDB listing will be updated via WebSocket event, not here
    },
  })
}

export { useCreateUser }
```

### Mutation with Optimistic Update

```typescript
// src/frontend/features/users/services/useUpdateUser.ts
import { useMutation, useQueryClient } from '@tanstack/react-query'
import { apiClient } from '@/services/api-client'
import { userKeys } from './keys'
import type { UpdateUserPayload, User } from '../types'

function useUpdateUser(userId: string) {
  const queryClient = useQueryClient()

  return useMutation({
    mutationFn: async (payload: UpdateUserPayload): Promise<User> => {
      const response = await apiClient.put<{ data: User }>(
        `/api/v1/users/${userId}`,
        payload
      )
      return response.data.data
    },
    // Optimistic update for immediate UI feedback
    onMutate: async (payload) => {
      // Cancel in-flight queries
      await queryClient.cancelQueries({ queryKey: userKeys.detail(userId) })

      // Snapshot previous value
      const previous = queryClient.getQueryData<User>(userKeys.detail(userId))

      // Optimistically update cache
      if (previous) {
        queryClient.setQueryData<User>(userKeys.detail(userId), {
          ...previous,
          ...payload,
        })
      }

      return { previous }
    },
    onError: (_err, _payload, context) => {
      // Rollback on error
      if (context?.previous) {
        queryClient.setQueryData(userKeys.detail(userId), context.previous)
      }
    },
    onSettled: () => {
      // Always refetch to ensure server truth
      queryClient.invalidateQueries({ queryKey: userKeys.detail(userId) })
    },
  })
}

export { useUpdateUser }
```

### Delete Mutation

```typescript
function useDeleteUser() {
  const queryClient = useQueryClient()

  return useMutation({
    mutationFn: async (userId: string): Promise<void> => {
      await apiClient.delete(`/api/v1/users/${userId}`)
    },
    onSuccess: (_data, userId) => {
      queryClient.removeQueries({ queryKey: userKeys.detail(userId) })
      queryClient.invalidateQueries({ queryKey: userKeys.lists() })
    },
  })
}
```

## Error Handling Pattern

```typescript
// src/frontend/services/api-client.ts
import type { AxiosError } from 'axios'

interface ApiError {
  code: string
  message: string
  details?: Record<string, string[]>
}

interface ApiResponse<T> {
  data: T
  error: null
}

interface ApiErrorResponse {
  data: null
  error: ApiError
}

// Type guard for API errors
function isApiError(error: unknown): error is AxiosError<ApiErrorResponse> {
  return (
    error instanceof Error &&
    'response' in error &&
    typeof (error as AxiosError).response?.data === 'object'
  )
}

// Usage in components:
function UserForm() {
  const createUser = useCreateUser()

  const handleSubmit = async (data: CreateUserPayload) => {
    try {
      await createUser.mutateAsync(data)
    } catch (error) {
      if (isApiError(error)) {
        const apiError = error.response?.data.error
        // Handle field-level errors
        if (apiError?.details) {
          Object.entries(apiError.details).forEach(([field, messages]) => {
            form.setError(field, { message: messages[0] })
          })
        }
      }
    }
  }
}
```

## Loading & Error States in Components

```typescript
function UserDetailPage({ userId }: { userId: string }) {
  const { data: user, isLoading, isError, error } = useUser({ userId })

  if (isLoading) {
    return <Skeleton className="mdt-h-48 mdt-w-full" />
  }

  if (isError) {
    return (
      <div className="mdt-text-destructive" role="alert">
        {isApiError(error) ? error.response?.data.error.message : 'Failed to load user'}
      </div>
    )
  }

  if (!user) return null

  return <UserDetail user={user} />
}
```

## Prefetching

```typescript
// Prefetch on hover (for navigation)
function UserRow({ user }: { user: UserSummary }) {
  const queryClient = useQueryClient()

  const handleMouseEnter = () => {
    queryClient.prefetchQuery({
      queryKey: userKeys.detail(user.id),
      queryFn: () => apiClient.get<{ data: User }>(`/api/v1/users/${user.id}`).then(r => r.data.data),
      staleTime: 60_000,  // Don't re-prefetch for 1 minute
    })
  }

  return (
    <TableRow onMouseEnter={handleMouseEnter}>
      <TableCell>{user.name}</TableCell>
    </TableRow>
  )
}
```

## Anti-Patterns

```typescript
// NEVER: Use TanStack Query for client-side filtering on listings
const { data } = useQuery({
  queryKey: ['users', filters],
  queryFn: () => fetchUsers(filters),  // BAD — use DuckDB for listing sort/filter
})

// NEVER: Store query data in Redux
const users = useQuery(...)
dispatch(setUsers(users.data))  // BAD — TanStack IS the cache

// NEVER: Forget query keys factory
useQuery({ queryKey: ['users', userId] })  // BAD — use userKeys.detail(userId)

// NEVER: Use string keys directly
useQuery({ queryKey: 'users' })  // BAD — always use arrays

// NEVER: Mutate query data directly
queryClient.getQueryData(['users'])?.push(newUser)  // BAD — immutable updates only

// NEVER: Set staleTime to 0 for DuckDB initial fetch
// BAD — causes unnecessary refetches. DuckDB handles freshness via WebSocket
```

## Common Mistakes

1. **Using TanStack Query for listing page sort/filter** — Listing pages with 50+ records should use DuckDB for client-side queries. TanStack Query fetches the initial full dataset for DuckDB, but sort/filter/search happens locally in DuckDB, not via repeated API calls.

2. **Storing query cache data in Redux** — TanStack Query IS the server-state cache. Copying `useQuery` results into Redux creates dual sources of truth and stale data bugs. Redux is for UI-only state.

3. **Forgetting query key factory** — Using inline array keys like `['users', userId]` scattered across files makes invalidation unreliable. Always use the key factory pattern (`userKeys.detail(id)`) so invalidation cascades correctly.

4. **Setting staleTime to 0 for DuckDB initial fetch** — The initial full dataset fetch for DuckDB should use `staleTime: Infinity` because DuckDB + WebSocket handle freshness. Setting `staleTime: 0` causes unnecessary refetches on every component mount.

5. **Mutating query data directly** — Never call `queryClient.getQueryData()` and modify the returned object in place. This bypasses React's reactivity. Use `queryClient.setQueryData()` with a new object for optimistic updates.
