// [traces-to: ALL frontend features]
import React, { lazy, Suspense } from 'react';
import {
  createBrowserRouter,
  RouterProvider,
  Navigate,
  type RouteObject,
} from 'react-router-dom';
import { AuthLayout } from '@/components/layouts/AuthLayout';
import { DashboardLayout } from '@/components/layouts/DashboardLayout';
import { AuthGuard } from '@/components/common/AuthGuard';
import { Skeleton } from '@/components/common/Skeleton';

function PageSuspense({ children }: { children: React.ReactNode }): React.JSX.Element {
  return (
    <Suspense
      fallback={
        <div className="mdt-flex mdt-h-64 mdt-items-center mdt-justify-center mdt-p-8">
          <Skeleton className="mdt-h-8 mdt-w-full mdt-max-w-md" />
        </div>
      }
    >
      {children}
    </Suspense>
  );
}

// Auth pages
const SignInPage = lazy(() => import('../features/auth/pages/SignInPage'));
const PasswordResetPage = lazy(() => import('../features/auth/pages/PasswordResetPage'));
const ResetConfirmPage = lazy(() => import('../features/auth/pages/ResetConfirmPage'));

// Dashboard pages
const DashboardPage = lazy(() => import('../features/dashboard/pages/DashboardPage'));

// User management
const UserManagementPage = lazy(() => import('../features/users/pages/UserManagementPage'));
const UserCreatePage = lazy(() => import('../features/users/pages/UserCreatePage'));
const UserDetailPage = lazy(() => import('../features/users/pages/UserDetailPage'));
const UserEditPage = lazy(() => import('../features/users/pages/UserEditPage'));

// Role management
const RoleManagementPage = lazy(() => import('../features/roles/pages/RoleManagementPage'));
const RoleCreatePage = lazy(() => import('../features/roles/pages/RoleCreatePage'));
const RoleDetailPage = lazy(() => import('../features/roles/pages/RoleDetailPage'));

// Settings
const AccountSettingsPage = lazy(() => import('../features/settings/pages/AccountSettingsPage'));

// Incidents
const IncidentListPage = lazy(() => import('../features/incidents/pages/IncidentListPage'));
const IncidentCreatePage = lazy(() => import('../features/incidents/pages/IncidentCreatePage'));
const IncidentDetailPage = lazy(() => import('../features/incidents/pages/IncidentDetailPage'));

// Admin
const CategoryManagementPage = lazy(() => import('../features/categories/pages/CategoryManagementPage'));
const CustomFieldManagementPage = lazy(() => import('../features/custom-fields/pages/CustomFieldManagementPage'));
const SLAConfigPage = lazy(() => import('../features/sla/pages/SLAConfigPage'));
const NotificationSettingsPage = lazy(() => import('../features/notifications/pages/NotificationSettingsPage'));
const TemplateCreatePage = lazy(() => import('../features/notifications/pages/TemplateCreatePage'));
const TemplateEditPage = lazy(() => import('../features/notifications/pages/TemplateEditPage'));

const routes: RouteObject[] = [
  {
    element: <AuthLayout />,
    children: [
      { path: '/sign-in', element: <PageSuspense><SignInPage /></PageSuspense> },
      { path: '/password-reset', element: <PageSuspense><PasswordResetPage /></PageSuspense> },
      { path: '/password-reset/confirm', element: <PageSuspense><ResetConfirmPage /></PageSuspense> },
    ],
  },
  {
    element: <AuthGuard><DashboardLayout /></AuthGuard>,
    children: [
      { path: '/', element: <PageSuspense><DashboardPage /></PageSuspense> },
      { path: '/users', element: <PageSuspense><UserManagementPage /></PageSuspense> },
      { path: '/users/create', element: <PageSuspense><UserCreatePage /></PageSuspense> },
      { path: '/users/:id', element: <PageSuspense><UserDetailPage /></PageSuspense> },
      { path: '/users/:id/edit', element: <PageSuspense><UserEditPage /></PageSuspense> },
      { path: '/roles', element: <PageSuspense><RoleManagementPage /></PageSuspense> },
      { path: '/roles/create', element: <PageSuspense><RoleCreatePage /></PageSuspense> },
      { path: '/roles/:id', element: <PageSuspense><RoleDetailPage /></PageSuspense> },
      { path: '/settings/account', element: <PageSuspense><AccountSettingsPage /></PageSuspense> },
      { path: '/incidents', element: <PageSuspense><IncidentListPage /></PageSuspense> },
      { path: '/incidents/create', element: <PageSuspense><IncidentCreatePage /></PageSuspense> },
      { path: '/incidents/:id', element: <PageSuspense><IncidentDetailPage /></PageSuspense> },
      { path: '/admin/categories', element: <PageSuspense><CategoryManagementPage /></PageSuspense> },
      { path: '/admin/custom-fields', element: <PageSuspense><CustomFieldManagementPage /></PageSuspense> },
      { path: '/admin/sla', element: <PageSuspense><SLAConfigPage /></PageSuspense> },
      { path: '/admin/notifications', element: <PageSuspense><NotificationSettingsPage /></PageSuspense> },
      { path: '/notifications/templates/new', element: <PageSuspense><TemplateCreatePage /></PageSuspense> },
      { path: '/notifications/templates/:id/edit', element: <PageSuspense><TemplateEditPage /></PageSuspense> },
    ],
  },
  { path: '*', element: <Navigate to="/sign-in" replace /> },
];

const router = createBrowserRouter(routes);

function AppRouter(): React.JSX.Element {
  return <RouterProvider router={router} />;
}

AppRouter.displayName = 'AppRouter';

export { AppRouter, router };
