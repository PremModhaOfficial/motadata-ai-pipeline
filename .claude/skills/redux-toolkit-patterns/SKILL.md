---
name: redux-toolkit-patterns
description: Redux Toolkit patterns for the Motadata frontend. Covers store configuration, createSlice for UI-only state, typed hooks, selectors with createSelector, middleware setup, and strict boundary enforcement (no server data in Redux). Use when generating store slices, UI state management, or global client-side state.
---

# Redux Toolkit Patterns

Client-side UI state management. Redux stores ONLY UI state — never server data.

## When to Activate

- When creating Redux slices in `src/frontend/features/<feature>/store/`
- When configuring the global Redux store
- When defining selectors for derived state
- When managing UI state: sidebar, modals, filters, selections, theme preference
- Used by: state-architect, page-generator, component-generator

## Data Layer Boundary (CRITICAL)

Redux Toolkit is used for:
- UI state: sidebar open/close, active tab, selected rows, active filters
- User preferences: theme, locale, table column visibility
- Transient UI: modal open state, toast queue, loading overlays

Redux Toolkit is NOT used for:
- Server data (use TanStack Query for CRUD, DuckDB for listings)
- Auth tokens (use memory + HttpOnly cookie)
- Real-time data (use WebSocket → DuckDB)

**Storing server data in Redux is a code review BLOCKER.**

## Store Configuration

```typescript
// src/frontend/store/store.ts
import { configureStore } from '@reduxjs/toolkit'
import { sidebarReducer } from '@/features/layout/store/sidebarSlice'
import { themeReducer } from '@/features/theme/store/themeSlice'
import { tableReducer } from '@/features/common/store/tableSlice'

const store = configureStore({
  reducer: {
    sidebar: sidebarReducer,
    theme: themeReducer,
    table: tableReducer,
  },
  middleware: (getDefaultMiddleware) =>
    getDefaultMiddleware({
      serializableCheck: true,    // Keep enabled — catches bugs
      immutableCheck: true,       // Keep enabled — catches mutations
    }),
  devTools: import.meta.env.DEV,
})

type RootState = ReturnType<typeof store.getState>
type AppDispatch = typeof store.dispatch

export { store }
export type { RootState, AppDispatch }
```

### Typed Hooks

```typescript
// src/frontend/store/hooks.ts
import { useDispatch, useSelector, type TypedUseSelectorHook } from 'react-redux'
import type { RootState, AppDispatch } from './store'

const useAppDispatch = useDispatch.withTypes<AppDispatch>()
const useAppSelector: TypedUseSelectorHook<RootState> = useSelector

export { useAppDispatch, useAppSelector }
```

## createSlice Pattern

### Simple UI Slice

```typescript
// src/frontend/features/layout/store/sidebarSlice.ts
import { createSlice, type PayloadAction } from '@reduxjs/toolkit'

interface SidebarState {
  isOpen: boolean
  activeGroup: string | null
}

const initialState: SidebarState = {
  isOpen: true,
  activeGroup: null,
}

const sidebarSlice = createSlice({
  name: 'sidebar',
  initialState,
  reducers: {
    toggleSidebar(state) {
      state.isOpen = !state.isOpen
    },
    setSidebarOpen(state, action: PayloadAction<boolean>) {
      state.isOpen = action.payload
    },
    setActiveGroup(state, action: PayloadAction<string | null>) {
      state.activeGroup = action.payload
    },
  },
})

const { toggleSidebar, setSidebarOpen, setActiveGroup } = sidebarSlice.actions
const sidebarReducer = sidebarSlice.reducer

export { sidebarReducer, toggleSidebar, setSidebarOpen, setActiveGroup }
```

### Table UI State Slice

```typescript
// src/frontend/features/common/store/tableSlice.ts
import { createSlice, type PayloadAction } from '@reduxjs/toolkit'

interface TableViewState {
  selectedRows: readonly string[]
  visibleColumns: readonly string[]
  density: 'compact' | 'normal' | 'comfortable'
}

interface TableState {
  /** Keyed by table identifier (e.g., "users-list", "incidents-list") */
  views: Record<string, TableViewState>
}

const defaultView: TableViewState = {
  selectedRows: [],
  visibleColumns: [],
  density: 'normal',
}

const initialState: TableState = {
  views: {},
}

const tableSlice = createSlice({
  name: 'table',
  initialState,
  reducers: {
    setSelectedRows(
      state,
      action: PayloadAction<{ tableId: string; rows: readonly string[] }>
    ) {
      const { tableId, rows } = action.payload
      const view = state.views[tableId] ?? { ...defaultView }
      state.views[tableId] = { ...view, selectedRows: rows }
    },

    toggleRowSelection(
      state,
      action: PayloadAction<{ tableId: string; rowId: string }>
    ) {
      const { tableId, rowId } = action.payload
      const view = state.views[tableId] ?? { ...defaultView }
      const selected = [...view.selectedRows]
      const index = selected.indexOf(rowId)

      if (index >= 0) {
        selected.splice(index, 1)
      } else {
        selected.push(rowId)
      }

      state.views[tableId] = { ...view, selectedRows: selected }
    },

    clearSelection(state, action: PayloadAction<string>) {
      const view = state.views[action.payload]
      if (view) {
        state.views[action.payload] = { ...view, selectedRows: [] }
      }
    },

    setVisibleColumns(
      state,
      action: PayloadAction<{ tableId: string; columns: readonly string[] }>
    ) {
      const { tableId, columns } = action.payload
      const view = state.views[tableId] ?? { ...defaultView }
      state.views[tableId] = { ...view, visibleColumns: columns }
    },

    setDensity(
      state,
      action: PayloadAction<{ tableId: string; density: TableViewState['density'] }>
    ) {
      const { tableId, density } = action.payload
      const view = state.views[tableId] ?? { ...defaultView }
      state.views[tableId] = { ...view, density }
    },
  },
})

const {
  setSelectedRows,
  toggleRowSelection,
  clearSelection,
  setVisibleColumns,
  setDensity,
} = tableSlice.actions
const tableReducer = tableSlice.reducer

export {
  tableReducer,
  setSelectedRows,
  toggleRowSelection,
  clearSelection,
  setVisibleColumns,
  setDensity,
}
export type { TableState, TableViewState }
```

## Selector Pattern

### Simple Selectors

```typescript
// src/frontend/features/layout/store/sidebarSelectors.ts
import type { RootState } from '@/store/store'

const selectIsSidebarOpen = (state: RootState): boolean => state.sidebar.isOpen
const selectActiveGroup = (state: RootState): string | null => state.sidebar.activeGroup

export { selectIsSidebarOpen, selectActiveGroup }
```

### Memoized Selectors with createSelector

```typescript
// src/frontend/features/common/store/tableSelectors.ts
import { createSelector } from '@reduxjs/toolkit'
import type { RootState } from '@/store/store'

const selectTableViews = (state: RootState) => state.table.views

const selectTableView = createSelector(
  [selectTableViews, (_state: RootState, tableId: string) => tableId],
  (views, tableId) => views[tableId] ?? { selectedRows: [], visibleColumns: [], density: 'normal' as const }
)

const selectSelectedRowCount = createSelector(
  [selectTableView],
  (view) => view.selectedRows.length
)

const selectHasSelection = createSelector(
  [selectSelectedRowCount],
  (count) => count > 0
)

export { selectTableView, selectSelectedRowCount, selectHasSelection }
```

## Usage in Components

```typescript
import { useAppDispatch, useAppSelector } from '@/store/hooks'
import { toggleSidebar, selectIsSidebarOpen } from '@/features/layout/store'

function SidebarToggle() {
  const dispatch = useAppDispatch()
  const isOpen = useAppSelector(selectIsSidebarOpen)

  return (
    <Button
      variant="ghost"
      onClick={() => dispatch(toggleSidebar())}
      aria-expanded={isOpen}
      aria-label={isOpen ? 'Close sidebar' : 'Open sidebar'}
    >
      {isOpen ? <ChevronLeftIcon /> : <ChevronRightIcon />}
    </Button>
  )
}
```

## File Organization

```text
src/frontend/store/
  ├── store.ts              # configureStore, type exports
  └── hooks.ts              # useAppDispatch, useAppSelector

src/frontend/features/<feature>/store/
  ├── <name>Slice.ts        # createSlice + actions + reducer export
  ├── <name>Selectors.ts    # Selectors (simple + createSelector)
  └── index.ts              # Re-exports
```

## Slice Size Rules

- Max 300 lines per slice file
- Max 10 reducers per slice
- If a slice grows beyond these limits, split by sub-domain

## Anti-Patterns

```typescript
// NEVER: Store server data in Redux
dispatch(setUsers(apiResponse.data))  // BAD — use TanStack Query or DuckDB

// NEVER: Store auth tokens in Redux
dispatch(setToken(jwt))  // BAD — use memory + HttpOnly cookie

// NEVER: Derive data in reducers that belongs to selectors
// BAD:
reducers: {
  setUsers(state, action) {
    state.users = action.payload
    state.activeUserCount = action.payload.filter(u => u.active).length  // BAD
  }
}
// GOOD: Use createSelector for derived data

// NEVER: Use Redux for transient form state
dispatch(setFormField('email', value))  // BAD — use React Hook Form

// NEVER: Create non-serializable state
dispatch(setCallback(() => console.log('hi')))  // BAD — functions not serializable

// NEVER: Import store directly in components
import { store } from '@/store/store'
store.dispatch(...)  // BAD — use useAppDispatch hook

// NEVER: Forget to export types
// Always export RootState, AppDispatch, and slice state types
```

## Common Mistakes

1. **Storing server/API data in Redux** — Server data belongs in TanStack Query (CRUD) or DuckDB (listings). Redux is for UI-only state (sidebar, modals, selections, theme). Storing server data in Redux is a code review BLOCKER.

2. **Storing auth tokens in Redux** — Access tokens must live in memory only (module-level variable). Refresh tokens go in HttpOnly cookies. Redux state is accessible via DevTools, making tokens visible to XSS attacks.

3. **Using Redux for form state** — Form field values, validation errors, and touched state belong in React Hook Form, not Redux. Using Redux for form state causes unnecessary global re-renders and fights against RHF's optimized per-field rendering.

4. **Creating non-serializable state** — Redux requires all state to be serializable (JSON-safe). Storing functions, class instances, or Date objects causes the serializable check middleware to warn and breaks time-travel debugging.

5. **Importing store directly in components** — Using `import { store } from '@/store/store'` and `store.dispatch()` bypasses React-Redux's subscription system. Always use `useAppDispatch()` and `useAppSelector()` hooks.
