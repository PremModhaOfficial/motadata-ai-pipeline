// [traces-to: ALL frontend features]
import { createSlice, type PayloadAction } from '@reduxjs/toolkit';

interface SidebarState {
  isCollapsed: boolean;
  activeNavItem: string | null;
}

const initialState: SidebarState = {
  isCollapsed: false,
  activeNavItem: null,
};

const sidebarSlice = createSlice({
  name: 'sidebar',
  initialState,
  reducers: {
    toggleSidebar: (state) => {
      state.isCollapsed = !state.isCollapsed;
    },
    setSidebarCollapsed: (state, action: PayloadAction<boolean>) => {
      state.isCollapsed = action.payload;
    },
    setActiveNavItem: (state, action: PayloadAction<string | null>) => {
      state.activeNavItem = action.payload;
    },
  },
});

export const { toggleSidebar, setSidebarCollapsed, setActiveNavItem } = sidebarSlice.actions;
export const sidebarReducer = sidebarSlice.reducer;
