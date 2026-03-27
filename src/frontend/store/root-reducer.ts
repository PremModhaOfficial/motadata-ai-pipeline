// [traces-to: frontend-scaffold]
import { combineReducers } from '@reduxjs/toolkit';

// Feature slices are registered here as they are implemented by page-generator agents.
// ASSUMPTION: Feature slices (incidentUiSlice, configUiSlice) will be added by
// their respective feature agents in Wave 2A. This root reducer is intentionally
// minimal at scaffold time.

export const rootReducer = combineReducers({
  // incidentUi: incidentUiSlice.reducer,   // added by incident-core feature agent
  // configUi: configUiSlice.reducer,       // added by incident-config feature agent
});

export type RootReducerState = ReturnType<typeof rootReducer>;
