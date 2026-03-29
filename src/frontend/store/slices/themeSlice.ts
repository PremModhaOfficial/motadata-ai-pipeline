// [traces-to: FE-FND-07.2]
import { createSlice, type PayloadAction } from '@reduxjs/toolkit';

type ThemePreference = 'light' | 'dark' | 'system';

interface ThemeState {
  preference: ThemePreference;
  /** Resolved theme after applying system preference */
  resolved: 'light' | 'dark';
}

const initialState: ThemeState = {
  preference: 'system',
  resolved: 'light',
};

const themeSlice = createSlice({
  name: 'theme',
  initialState,
  reducers: {
    setThemePreference: (state, action: PayloadAction<ThemePreference>) => {
      state.preference = action.payload;
    },
    setResolvedTheme: (state, action: PayloadAction<'light' | 'dark'>) => {
      state.resolved = action.payload;
      // Apply .dark class to <html> element
      if (typeof document !== 'undefined') {
        document.documentElement.classList.toggle('dark', action.payload === 'dark');
      }
    },
  },
});

export const { setThemePreference, setResolvedTheme } = themeSlice.actions;
export const themeReducer = themeSlice.reducer;
