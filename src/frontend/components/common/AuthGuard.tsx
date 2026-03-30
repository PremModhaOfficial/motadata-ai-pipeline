// [traces-to: FE-FND-01.1]
import React from 'react';
import { Navigate, useLocation } from 'react-router-dom';
import { useAppSelector } from '@/store/index';
import { getAccessToken } from '@/services/api-client';

function AuthGuard({ children }: { children: React.ReactNode }): React.JSX.Element {
  const location = useLocation();
  const authUser = useAppSelector((s) => s.auth.user);
  const token = getAccessToken();

  // In dev mode, allow access if no auth is configured
  if (!token && !authUser) {
    return <Navigate to="/sign-in" state={{ from: location }} replace />;
  }

  return <>{children}</>;
}

AuthGuard.displayName = 'AuthGuard';

export { AuthGuard };
