// [traces-to: FE-FND-01.1, FE-FND-01.2]
// TanStack Query hooks for auth — placeholder definitions, wired per-story
import { useMutation, type UseMutationOptions } from '@tanstack/react-query';
import { apiClient } from '@/services/api-client';
import type { ApiClientError } from '@/types/api';
import type {
  SignInResponse,
  SignOutResponse,
  PasswordResetResponse,
  PasswordResetConfirmResponse,
} from '../types';
import type { SignInCredentials, PasswordResetRequest, PasswordResetConfirm } from '@/types/auth';

// --- API functions ---

async function signIn(credentials: SignInCredentials): Promise<SignInResponse> {
  return apiClient.post<SignInResponse>('/v1/auth/sign-in', credentials);
}

async function signOut(): Promise<SignOutResponse> {
  return apiClient.post<SignOutResponse>('/v1/auth/sign-out', {});
}

async function requestPasswordReset(data: PasswordResetRequest): Promise<PasswordResetResponse> {
  return apiClient.post<PasswordResetResponse>('/v1/auth/password/reset-request', data);
}

async function confirmPasswordReset(data: PasswordResetConfirm): Promise<PasswordResetConfirmResponse> {
  return apiClient.post<PasswordResetConfirmResponse>('/v1/auth/password/reset-complete', data);
}

// --- TanStack Query hooks ---

export function useSignIn(
  options?: Omit<UseMutationOptions<SignInResponse, ApiClientError, SignInCredentials>, 'mutationFn'>,
) {
  return useMutation<SignInResponse, ApiClientError, SignInCredentials>({
    mutationFn: signIn,
    ...options,
  });
}

export function useSignOut(
  options?: Omit<UseMutationOptions<SignOutResponse, ApiClientError, void>, 'mutationFn'>,
) {
  return useMutation<SignOutResponse, ApiClientError, void>({
    mutationFn: signOut,
    ...options,
  });
}

export function usePasswordReset(
  options?: Omit<UseMutationOptions<PasswordResetResponse, ApiClientError, PasswordResetRequest>, 'mutationFn'>,
) {
  return useMutation<PasswordResetResponse, ApiClientError, PasswordResetRequest>({
    mutationFn: requestPasswordReset,
    ...options,
  });
}

export function usePasswordResetConfirm(
  options?: Omit<UseMutationOptions<PasswordResetConfirmResponse, ApiClientError, PasswordResetConfirm>, 'mutationFn'>,
) {
  return useMutation<PasswordResetConfirmResponse, ApiClientError, PasswordResetConfirm>({
    mutationFn: confirmPasswordReset,
    ...options,
  });
}
