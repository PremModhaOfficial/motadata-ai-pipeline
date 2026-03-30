// [traces-to: FE-FND-01.1, FE-FND-01.2]
import { useAppSelector, useAppDispatch } from '@/store/index';
import { setAuthUser, clearAuth, setAuthLoading } from '@/store/slices/authSlice';
import { setAccessToken } from '@/services/api-client';
import { type AuthUser, type SignInCredentials } from '@/types/auth';
import { apiClient } from '@/services/api-client';

interface UseAuthReturn {
  user: AuthUser | null;
  isAuthenticated: boolean;
  isLoading: boolean;
  signIn: (credentials: SignInCredentials) => Promise<void>;
  signOut: () => Promise<void>;
}

interface SignInResponse {
  user: AuthUser;
  access_token: string;
}

export function useAuth(): UseAuthReturn {
  const dispatch = useAppDispatch();
  const { user, isAuthenticated, isLoading } = useAppSelector((s) => s.auth);

  const signIn = async (credentials: SignInCredentials): Promise<void> => {
    dispatch(setAuthLoading(true));
    const response = await apiClient.post<SignInResponse>('/api/v1/auth/sign-in', credentials);
    setAccessToken(response.access_token);
    dispatch(setAuthUser(response.user));
  };

  const signOut = async (): Promise<void> => {
    try {
      await apiClient.post('/api/v1/auth/sign-out', {});
    } finally {
      setAccessToken(null);
      dispatch(clearAuth());
      window.location.href = '/sign-in';
    }
  };

  return { user, isAuthenticated, isLoading, signIn, signOut };
}
