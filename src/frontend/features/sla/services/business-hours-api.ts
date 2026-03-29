// [traces-to: FE-INC-05.0]
import { useQuery, useMutation, type UseQueryOptions, type UseMutationOptions } from '@tanstack/react-query';
import { apiClient } from '@/services/api-client';
import type { ApiClientError } from '@/types/api';
import type { BusinessHours, BusinessHoursListResponse, BusinessHoursFormValues } from '../types';

export const businessHoursKeys = {
  all: ['business-hours'] as const,
  lists: () => [...businessHoursKeys.all, 'list'] as const,
  detail: (id: string) => [...businessHoursKeys.all, 'detail', id] as const,
};

async function fetchBusinessHoursList(): Promise<BusinessHoursListResponse> {
  return apiClient.get<BusinessHoursListResponse>('/v1/business-hours');
}

async function fetchBusinessHours(id: string): Promise<BusinessHours> {
  return apiClient.get<BusinessHours>(`/v1/business-hours/${id}`);
}

async function createBusinessHours(data: BusinessHoursFormValues): Promise<BusinessHours> {
  return apiClient.post<BusinessHours>('/v1/business-hours', data);
}

async function updateBusinessHours(args: { id: string; data: BusinessHoursFormValues }): Promise<BusinessHours> {
  return apiClient.patch<BusinessHours>(`/v1/business-hours/${args.id}`, args.data);
}

async function deleteBusinessHours(id: string): Promise<void> {
  return apiClient.delete<void>(`/v1/business-hours/${id}`);
}

export function useBusinessHoursList(
  options?: Omit<UseQueryOptions<BusinessHoursListResponse, ApiClientError>, 'queryKey' | 'queryFn'>,
) {
  return useQuery<BusinessHoursListResponse, ApiClientError>({
    queryKey: businessHoursKeys.lists(),
    queryFn: fetchBusinessHoursList,
    staleTime: 120_000,
    gcTime: 300_000,
    ...options,
  });
}

export function useBusinessHours(
  id: string,
  options?: Omit<UseQueryOptions<BusinessHours, ApiClientError>, 'queryKey' | 'queryFn'>,
) {
  return useQuery<BusinessHours, ApiClientError>({
    queryKey: businessHoursKeys.detail(id),
    queryFn: () => fetchBusinessHours(id),
    staleTime: 120_000,
    gcTime: 300_000,
    enabled: Boolean(id),
    ...options,
  });
}

export function useCreateBusinessHours(
  options?: Omit<UseMutationOptions<BusinessHours, ApiClientError, BusinessHoursFormValues>, 'mutationFn'>,
) {
  return useMutation<BusinessHours, ApiClientError, BusinessHoursFormValues>({
    mutationFn: createBusinessHours,
    ...options,
  });
}

export function useUpdateBusinessHours(
  options?: Omit<UseMutationOptions<BusinessHours, ApiClientError, { id: string; data: BusinessHoursFormValues }>, 'mutationFn'>,
) {
  return useMutation<BusinessHours, ApiClientError, { id: string; data: BusinessHoursFormValues }>({
    mutationFn: updateBusinessHours,
    ...options,
  });
}

export function useDeleteBusinessHours(
  options?: Omit<UseMutationOptions<void, ApiClientError, string>, 'mutationFn'>,
) {
  return useMutation<void, ApiClientError, string>({
    mutationFn: deleteBusinessHours,
    ...options,
  });
}
