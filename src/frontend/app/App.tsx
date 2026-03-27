// [traces-to: frontend-scaffold]
import { Suspense } from 'react';
import { Provider as ReduxProvider } from 'react-redux';
import { QueryClientProvider } from '@tanstack/react-query';
import { RouterProvider } from 'react-router-dom';
import { I18nextProvider } from 'react-i18next';
import { store } from '@/store';
import { queryClient } from '@/app/query-client';
import { router } from '@/app/router';
import { i18n } from '@/i18n';

/**
 * Provider nesting order (outermost → innermost):
 * 1. ReduxProvider    — UI state (no async init needed)
 * 2. QueryClientProvider — server state cache
 * 3. I18nextProvider  — translations
 * 4. RouterProvider   — routing (must be innermost to access query/redux in route loaders)
 * 5. Suspense         — lazy route fallback (handled inside RouterProvider)
 */
function App(): JSX.Element {
  return (
    <ReduxProvider store={store}>
      <QueryClientProvider client={queryClient}>
        <I18nextProvider i18n={i18n}>
          <Suspense fallback={null}>
            <RouterProvider router={router} />
          </Suspense>
        </I18nextProvider>
      </QueryClientProvider>
    </ReduxProvider>
  );
}

App.displayName = 'App';

export default App;
