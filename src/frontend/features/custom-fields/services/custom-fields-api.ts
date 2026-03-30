// [traces-to: FE-INC-03.1, FE-INC-03.2, FE-INC-03.3]
import { useQuery, useMutation, type UseQueryOptions, type UseMutationOptions } from '@tanstack/react-query';
import { apiClient } from '@/services/api-client';
import type { ApiClientError } from '@/types/api';
import type { CustomField, CustomFieldListResponse, CustomFieldFormValues } from '../types';

export const customFieldKeys = {
  all: ['custom-fields'] as const,
  lists: () => [...customFieldKeys.all, 'list'] as const,
  detail: (id: string) => [...customFieldKeys.all, 'detail', id] as const,
};

async function fetchCustomFields(): Promise<CustomFieldListResponse> {
  return apiClient.get<CustomFieldListResponse>('/v1/custom-fields');
}

async function fetchCustomField(id: string): Promise<CustomField> {
  return apiClient.get<CustomField>(`/v1/custom-fields/${id}`);
}

async function createCustomField(data: CustomFieldFormValues): Promise<CustomField> {
  return apiClient.post<CustomField>('/v1/custom-fields', data);
}

async function updateCustomField(args: { id: string; data: CustomFieldFormValues }): Promise<CustomField> {
  return apiClient.patch<CustomField>(`/v1/custom-fields/${args.id}`, args.data);
}

async function deleteCustomField(id: string): Promise<void> {
  return apiClient.delete<void>(`/v1/custom-fields/${id}`);
}

export function useCustomFields(
  options?: Omit<UseQueryOptions<CustomFieldListResponse, ApiClientError>, 'queryKey' | 'queryFn'>,
) {
  return useQuery<CustomFieldListResponse, ApiClientError>({
    queryKey: customFieldKeys.lists(),
    queryFn: fetchCustomFields,
    staleTime: 120_000,
    gcTime: 300_000,
    ...options,
  });
}

export function useCustomField(
  id: string,
  options?: Omit<UseQueryOptions<CustomField, ApiClientError>, 'queryKey' | 'queryFn'>,
) {
  return useQuery<CustomField, ApiClientError>({
    queryKey: customFieldKeys.detail(id),
    queryFn: () => fetchCustomField(id),
    staleTime: 120_000,
    gcTime: 300_000,
    enabled: Boolean(id),
    ...options,
  });
}

export function useCreateCustomField(
  options?: Omit<UseMutationOptions<CustomField, ApiClientError, CustomFieldFormValues>, 'mutationFn'>,
) {
  return useMutation<CustomField, ApiClientError, CustomFieldFormValues>({
    mutationFn: createCustomField,
    ...options,
  });
}

export function useUpdateCustomField(
  options?: Omit<UseMutationOptions<CustomField, ApiClientError, { id: string; data: CustomFieldFormValues }>, 'mutationFn'>,
) {
  return useMutation<CustomField, ApiClientError, { id: string; data: CustomFieldFormValues }>({
    mutationFn: updateCustomField,
    ...options,
  });
}

export function useDeleteCustomField(
  options?: Omit<UseMutationOptions<void, ApiClientError, string>, 'mutationFn'>,
) {
  return useMutation<void, ApiClientError, string>({
    mutationFn: deleteCustomField,
    ...options,
  });
}
