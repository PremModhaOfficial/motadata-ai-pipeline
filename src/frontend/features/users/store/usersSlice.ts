// [traces-to: FE-FND-02.1, FE-FND-02.2, FE-FND-02.3]
// UI state ONLY — server data lives in TanStack Query
import { createSlice, type PayloadAction } from '@reduxjs/toolkit';
import type { UserListFilters } from '../types';

interface UsersUiState {
  filters: UserListFilters;
  selectedUserIds: string[];
  isFilterPanelOpen: boolean;
}

const initialState: UsersUiState = {
  filters: {},
  selectedUserIds: [],
  isFilterPanelOpen: false,
};

const usersSlice = createSlice({
  name: 'usersUi',
  initialState,
  reducers: {
    setUserFilters: (state, action: PayloadAction<UserListFilters>) => {
      state.filters = action.payload;
    },
    setSelectedUserIds: (state, action: PayloadAction<string[]>) => {
      state.selectedUserIds = action.payload;
    },
    toggleFilterPanel: (state) => {
      state.isFilterPanelOpen = !state.isFilterPanelOpen;
    },
    resetUsersUi: () => initialState,
  },
});

export const { setUserFilters, setSelectedUserIds, toggleFilterPanel, resetUsersUi } =
  usersSlice.actions;
export const usersUiReducer = usersSlice.reducer;
