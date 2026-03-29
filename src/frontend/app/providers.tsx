// [traces-to: ALL frontend features]
import React, { type ReactNode } from 'react';
import { Provider as ReduxProvider } from 'react-redux';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { I18nextProvider } from 'react-i18next';
import { store } from '@/store/index';
import i18n from '@/i18n/config';

// QueryClient with explicit staleTime/gcTime per CLAUDE.md Performance Standards
const queryClient = new QueryClient({
  defaultOptions: {
    queries: {
      staleTime: 30_000,       // 30 seconds
      gcTime: 5 * 60_000,      // 5 minutes
      retry: 1,
      refetchOnWindowFocus: false,
    },
    mutations: {
      retry: 0,
    },
  },
});

interface ProvidersProps {
  children: ReactNode;
}

// Provider nesting order (outermost to innermost):
// ErrorBoundary (in App.tsx) -> ReduxProvider -> QueryClientProvider
// -> I18nextProvider -> RouterProvider (in router.tsx)
// DuckDBProvider and ThemeProvider are injected by DashboardLayout on demand
function Providers({ children }: ProvidersProps): React.JSX.Element {
  return (
    <ReduxProvider store={store}>
      <QueryClientProvider client={queryClient}>
        <I18nextProvider i18n={i18n}>
          {children}
        </I18nextProvider>
      </QueryClientProvider>
    </ReduxProvider>
  );
}

Providers.displayName = 'Providers';

export { Providers, queryClient };
