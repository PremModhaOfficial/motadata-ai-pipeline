// [traces-to: FE-FND-03.1]
import { useQuery, useMutation, type UseQueryOptions, type UseMutationOptions } from '@tanstack/react-query';
import { apiClient } from '@/services/api-client';
import type { ApiClientError } from '@/types/api';
import type { Role, RoleListResponse, RoleFormValues, Permission } from '../types';

export const roleKeys = {
  all: ['roles'] as const,
  lists: () => [...roleKeys.all, 'list'] as const,
  list: (filters: Record<string, unknown>) => [...roleKeys.lists(), filters] as const,
  details: () => [...roleKeys.all, 'detail'] as const,
  detail: (id: string) => [...roleKeys.details(), id] as const,
  permissions: () => ['permissions'] as const,
};

async function fetchRoles(): Promise<RoleListResponse> {
  return apiClient.get<RoleListResponse>('/v1/roles');
}

async function fetchRole(id: string): Promise<Role> {
  return apiClient.get<Role>(`/v1/roles/${id}`);
}

async function fetchPermissions(): Promise<Permission[]> {
  return apiClient.get<Permission[]>('/v1/permissions');
}

async function createRole(data: RoleFormValues): Promise<Role> {
  return apiClient.post<Role>('/v1/roles', data);
}

async function updateRole(args: { id: string; data: RoleFormValues }): Promise<Role> {
  return apiClient.patch<Role>(`/v1/roles/${args.id}`, args.data);
}

async function deleteRole(id: string): Promise<void> {
  // Backend uses POST /v1/roles/{roleId}/deactivate — no DELETE endpoint exists
  return apiClient.post<void>(`/v1/roles/${id}/deactivate`, {});
}

export function useRoles(
  options?: Omit<UseQueryOptions<RoleListResponse, ApiClientError>, 'queryKey' | 'queryFn'>,
) {
  return useQuery<RoleListResponse, ApiClientError>({
    queryKey: roleKeys.lists(),
    queryFn: fetchRoles,
    staleTime: 60_000,
    gcTime: 300_000,
    ...options,
  });
}

export function useRole(
  id: string,
  options?: Omit<UseQueryOptions<Role, ApiClientError>, 'queryKey' | 'queryFn'>,
) {
  return useQuery<Role, ApiClientError>({
    queryKey: roleKeys.detail(id),
    queryFn: () => fetchRole(id),
    staleTime: 60_000,
    gcTime: 300_000,
    enabled: Boolean(id),
    ...options,
  });
}

export function usePermissions(
  options?: Omit<UseQueryOptions<Permission[], ApiClientError>, 'queryKey' | 'queryFn'>,
) {
  return useQuery<Permission[], ApiClientError>({
    queryKey: roleKeys.permissions(),
    queryFn: fetchPermissions,
    staleTime: 300_000,
    gcTime: 600_000,
    ...options,
  });
}

export function useCreateRole(
  options?: Omit<UseMutationOptions<Role, ApiClientError, RoleFormValues>, 'mutationFn'>,
) {
  return useMutation<Role, ApiClientError, RoleFormValues>({
    mutationFn: createRole,
    ...options,
  });
}

export function useUpdateRole(
  options?: Omit<UseMutationOptions<Role, ApiClientError, { id: string; data: RoleFormValues }>, 'mutationFn'>,
) {
  return useMutation<Role, ApiClientError, { id: string; data: RoleFormValues }>({
    mutationFn: updateRole,
    ...options,
  });
}

export function useDeleteRole(
  options?: Omit<UseMutationOptions<void, ApiClientError, string>, 'mutationFn'>,
) {
  return useMutation<void, ApiClientError, string>({
    mutationFn: deleteRole,
    ...options,
  });
}
