// [traces-to: FE-INC-05.1, FE-INC-05.2]
import { useQuery, useMutation, type UseQueryOptions, type UseMutationOptions } from '@tanstack/react-query';
import { apiClient } from '@/services/api-client';
import type { ApiClientError } from '@/types/api';
import type { SLATarget, SLATargetListResponse, SLATargetFormValues, SLATimer } from '../types';

export const slaKeys = {
  all: ['sla'] as const,
  targets: () => [...slaKeys.all, 'targets'] as const,
  timer: (incidentId: string) => [...slaKeys.all, 'timer', incidentId] as const,
};

async function fetchSLATargets(): Promise<SLATargetListResponse> {
  return apiClient.get<SLATargetListResponse>('/v1/sla-targets');
}

async function createSLATarget(data: SLATargetFormValues): Promise<SLATarget> {
  return apiClient.post<SLATarget>('/v1/sla-targets', data);
}

async function updateSLATarget(args: { id: string; data: SLATargetFormValues }): Promise<SLATarget> {
  return apiClient.patch<SLATarget>(`/v1/sla-targets/${args.id}`, args.data);
}

async function deleteSLATarget(id: string): Promise<void> {
  return apiClient.delete<void>(`/v1/sla-targets/${id}`);
}

async function fetchSLATimer(incidentId: string): Promise<SLATimer> {
  return apiClient.get<SLATimer>(`/v1/incidents/${incidentId}/sla`);
}

export function useSLATargets(
  options?: Omit<UseQueryOptions<SLATargetListResponse, ApiClientError>, 'queryKey' | 'queryFn'>,
) {
  return useQuery<SLATargetListResponse, ApiClientError>({
    queryKey: slaKeys.targets(),
    queryFn: fetchSLATargets,
    staleTime: 120_000,
    gcTime: 300_000,
    ...options,
  });
}

export function useSLATimer(
  incidentId: string,
  options?: Omit<UseQueryOptions<SLATimer, ApiClientError>, 'queryKey' | 'queryFn'>,
) {
  return useQuery<SLATimer, ApiClientError>({
    queryKey: slaKeys.timer(incidentId),
    queryFn: () => fetchSLATimer(incidentId),
    staleTime: 10_000,
    gcTime: 60_000,
    enabled: Boolean(incidentId),
    ...options,
  });
}

export function useCreateSLATarget(
  options?: Omit<UseMutationOptions<SLATarget, ApiClientError, SLATargetFormValues>, 'mutationFn'>,
) {
  return useMutation<SLATarget, ApiClientError, SLATargetFormValues>({
    mutationFn: createSLATarget,
    ...options,
  });
}

export function useUpdateSLATarget(
  options?: Omit<UseMutationOptions<SLATarget, ApiClientError, { id: string; data: SLATargetFormValues }>, 'mutationFn'>,
) {
  return useMutation<SLATarget, ApiClientError, { id: string; data: SLATargetFormValues }>({
    mutationFn: updateSLATarget,
    ...options,
  });
}

export function useDeleteSLATarget(
  options?: Omit<UseMutationOptions<void, ApiClientError, string>, 'mutationFn'>,
) {
  return useMutation<void, ApiClientError, string>({
    mutationFn: deleteSLATarget,
    ...options,
  });
}
