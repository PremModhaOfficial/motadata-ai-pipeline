// [traces-to: ALL frontend features]
import React, { Suspense } from 'react';
import { Providers } from '@/app/providers';
import { AppRouter } from '@/app/router';
import { ErrorBoundary } from '@/components/common/ErrorBoundary';
import { Skeleton } from '@/components/common/Skeleton';

function AppFallback(): React.JSX.Element {
  return (
    <div className="mdt-flex mdt-h-screen mdt-items-center mdt-justify-center">
      <Skeleton className="mdt-h-12 mdt-w-48" />
    </div>
  );
}

function App(): React.JSX.Element {
  return (
    <ErrorBoundary>
      <Providers>
        <Suspense fallback={<AppFallback />}>
          <AppRouter />
        </Suspense>
      </Providers>
    </ErrorBoundary>
  );
}

App.displayName = 'App';

export default App;
