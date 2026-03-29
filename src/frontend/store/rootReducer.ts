// [traces-to: ALL frontend features]
import { combineReducers } from '@reduxjs/toolkit';
import { sidebarReducer } from '@/store/slices/sidebarSlice';
import { themeReducer } from '@/store/slices/themeSlice';
import { notificationsReducer } from '@/store/slices/notificationsSlice';
import { authReducer } from '@/store/slices/authSlice';
import { usersUiReducer } from '@/features/users/store/usersSlice';
import { incidentsUiReducer } from '@/features/incidents/store/incidentsSlice';

// Root reducer — UI state ONLY
// Server data lives in TanStack Query, listing data in DuckDB
export const rootReducer = combineReducers({
  sidebar: sidebarReducer,
  theme: themeReducer,
  notifications: notificationsReducer,
  auth: authReducer,
  usersUi: usersUiReducer,
  incidentsUi: incidentsUiReducer,
});

export type RootReducer = typeof rootReducer;
