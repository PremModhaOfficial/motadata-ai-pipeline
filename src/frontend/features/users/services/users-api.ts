// [traces-to: FE-FND-02.1, FE-FND-02.2, FE-FND-02.3]
import { useQuery, useMutation, type UseQueryOptions, type UseMutationOptions } from '@tanstack/react-query';
import { apiClient } from '@/services/api-client';
import type { ApiClientError } from '@/types/api';
import type { User, UserListResponse, UserCreateFormValues, UserEditFormValues } from '../types';

// --- Query keys ---
export const userKeys = {
  all: ['users'] as const,
  lists: () => [...userKeys.all, 'list'] as const,
  list: (filters: Record<string, unknown>) => [...userKeys.lists(), filters] as const,
  details: () => [...userKeys.all, 'detail'] as const,
  detail: (id: string) => [...userKeys.details(), id] as const,
};

// --- API functions ---

async function fetchUsers(params?: Record<string, unknown>): Promise<UserListResponse> {
  const query = params ? `?${new URLSearchParams(params as Record<string, string>).toString()}` : '';
  return apiClient.get<UserListResponse>(`/v1/users${query}`);
}

async function fetchUser(id: string): Promise<User> {
  return apiClient.get<User>(`/v1/users/${id}`);
}

async function createUser(data: UserCreateFormValues): Promise<User> {
  return apiClient.post<User>('/v1/users', data);
}

async function updateUser(args: { id: string; data: UserEditFormValues }): Promise<User> {
  return apiClient.patch<User>(`/v1/users/${args.id}`, args.data);
}

async function deactivateUser(id: string): Promise<void> {
  return apiClient.patch<void>(`/v1/users/${id}/deactivate`, {});
}

// --- TanStack Query hooks ---

export function useUsers(
  filters?: Record<string, unknown>,
  options?: Omit<UseQueryOptions<UserListResponse, ApiClientError>, 'queryKey' | 'queryFn'>,
) {
  return useQuery<UserListResponse, ApiClientError>({
    queryKey: userKeys.list(filters ?? {}),
    queryFn: () => fetchUsers(filters),
    staleTime: 30_000,
    gcTime: 300_000,
    ...options,
  });
}

export function useUser(
  id: string,
  options?: Omit<UseQueryOptions<User, ApiClientError>, 'queryKey' | 'queryFn'>,
) {
  return useQuery<User, ApiClientError>({
    queryKey: userKeys.detail(id),
    queryFn: () => fetchUser(id),
    staleTime: 30_000,
    gcTime: 300_000,
    enabled: Boolean(id),
    ...options,
  });
}

export function useCreateUser(
  options?: Omit<UseMutationOptions<User, ApiClientError, UserCreateFormValues>, 'mutationFn'>,
) {
  return useMutation<User, ApiClientError, UserCreateFormValues>({
    mutationFn: createUser,
    ...options,
  });
}

export function useUpdateUser(
  options?: Omit<UseMutationOptions<User, ApiClientError, { id: string; data: UserEditFormValues }>, 'mutationFn'>,
) {
  return useMutation<User, ApiClientError, { id: string; data: UserEditFormValues }>({
    mutationFn: updateUser,
    ...options,
  });
}

export function useDeactivateUser(
  options?: Omit<UseMutationOptions<void, ApiClientError, string>, 'mutationFn'>,
) {
  return useMutation<void, ApiClientError, string>({
    mutationFn: deactivateUser,
    ...options,
  });
}
