// [traces-to: FE-INC-01.1, FE-INC-01.2, FE-INC-01.3]
// UI state ONLY — server data lives in TanStack Query
import { createSlice, type PayloadAction } from '@reduxjs/toolkit';
import type { IncidentListFilters } from '../types';

type ViewMode = 'table' | 'kanban';

interface IncidentsUiState {
  viewMode: ViewMode;
  filters: IncidentListFilters;
  activeFilterPresetId: string | null;
  selectedIncidentIds: string[];
  isFilterPanelOpen: boolean;
  detailActiveTab: string;
}

const initialState: IncidentsUiState = {
  viewMode: 'table',
  filters: {},
  activeFilterPresetId: null,
  selectedIncidentIds: [],
  isFilterPanelOpen: false,
  detailActiveTab: 'conversation',
};

const incidentsSlice = createSlice({
  name: 'incidentsUi',
  initialState,
  reducers: {
    setViewMode: (state, action: PayloadAction<ViewMode>) => {
      state.viewMode = action.payload;
    },
    setIncidentFilters: (state, action: PayloadAction<IncidentListFilters>) => {
      state.filters = action.payload;
    },
    setActiveFilterPreset: (state, action: PayloadAction<string | null>) => {
      state.activeFilterPresetId = action.payload;
    },
    setSelectedIncidentIds: (state, action: PayloadAction<string[]>) => {
      state.selectedIncidentIds = action.payload;
    },
    toggleIncidentFilterPanel: (state) => {
      state.isFilterPanelOpen = !state.isFilterPanelOpen;
    },
    setDetailActiveTab: (state, action: PayloadAction<string>) => {
      state.detailActiveTab = action.payload;
    },
    resetIncidentsUi: () => initialState,
  },
});

export const {
  setViewMode,
  setIncidentFilters,
  setActiveFilterPreset,
  setSelectedIncidentIds,
  toggleIncidentFilterPanel,
  setDetailActiveTab,
  resetIncidentsUi,
} = incidentsSlice.actions;

export const incidentsUiReducer = incidentsSlice.reducer;
