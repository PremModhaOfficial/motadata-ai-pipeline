// [traces-to: frontend-scaffold]
import { lazy, Suspense } from 'react';
import { createBrowserRouter, Navigate } from 'react-router-dom';

// Skeleton fallback for lazy pages
const PageSkeleton = (): JSX.Element => (
  <div className="mdt-flex mdt-items-center mdt-justify-center mdt-h-screen mdt-bg-background">
    <div className="mdt-animate-pulse mdt-text-muted-foreground">Loading...</div>
  </div>
);

// Lazy-loaded pages — populated by page-generator agents
const IncidentListPage = lazy(() =>
  import('@/features/incidents/pages/IncidentListPage').then((m) => ({
    default: m.IncidentListPage,
  })),
);

const withSuspense = (element: JSX.Element): JSX.Element => (
  <Suspense fallback={<PageSkeleton />}>{element}</Suspense>
);

export const router = createBrowserRouter([
  {
    path: '/',
    element: <Navigate to="/incidents" replace />,
  },
  {
    path: '/incidents',
    element: withSuspense(<IncidentListPage />),
  },
  {
    path: '*',
    element: (
      <div className="mdt-flex mdt-items-center mdt-justify-center mdt-h-screen">
        <div>
          <h1 className="mdt-text-2xl mdt-font-bold mdt-text-foreground">404 — Page Not Found</h1>
          <a href="/" className="mdt-text-primary mdt-underline mdt-mt-4 mdt-block">
            Return to Home
          </a>
        </div>
      </div>
    ),
  },
]);
