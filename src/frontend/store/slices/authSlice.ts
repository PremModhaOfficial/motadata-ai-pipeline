// [traces-to: FE-FND-01.1, FE-FND-01.2]
import { createSlice, type PayloadAction } from '@reduxjs/toolkit';
import { type AuthState, type AuthUser } from '@/types/auth';

const initialState: AuthState = {
  user: null,
  isAuthenticated: false,
  isLoading: true,
};

const authSlice = createSlice({
  name: 'auth',
  initialState,
  reducers: {
    setAuthUser: (state, action: PayloadAction<AuthUser>) => {
      state.user = action.payload;
      state.isAuthenticated = true;
      state.isLoading = false;
    },
    clearAuth: (state) => {
      state.user = null;
      state.isAuthenticated = false;
      state.isLoading = false;
    },
    setAuthLoading: (state, action: PayloadAction<boolean>) => {
      state.isLoading = action.payload;
    },
  },
});

export const { setAuthUser, clearAuth, setAuthLoading } = authSlice.actions;
export const authReducer = authSlice.reducer;
