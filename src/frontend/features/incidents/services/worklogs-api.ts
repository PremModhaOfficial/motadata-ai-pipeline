// [traces-to: FE-INC-04.2]
import { useQuery, useMutation, type UseQueryOptions, type UseMutationOptions } from '@tanstack/react-query';
import { apiClient } from '@/services/api-client';
import type { ApiClientError } from '@/types/api';
import type { WorklogEntry, WorklogEntryFormValues } from '../types';

export const worklogKeys = {
  all: (incidentId: string) => ['incidents', incidentId, 'worklogs'] as const,
};

async function fetchWorklogs(incidentId: string): Promise<WorklogEntry[]> {
  return apiClient.get<WorklogEntry[]>(`/v1/incidents/${incidentId}/worklogs`);
}

async function addWorklog(args: { incidentId: string; data: WorklogEntryFormValues }): Promise<WorklogEntry> {
  return apiClient.post<WorklogEntry>(`/v1/incidents/${args.incidentId}/worklogs`, args.data);
}

export function useWorklogs(
  incidentId: string,
  options?: Omit<UseQueryOptions<WorklogEntry[], ApiClientError>, 'queryKey' | 'queryFn'>,
) {
  return useQuery<WorklogEntry[], ApiClientError>({
    queryKey: worklogKeys.all(incidentId),
    queryFn: () => fetchWorklogs(incidentId),
    staleTime: 30_000,
    gcTime: 120_000,
    enabled: Boolean(incidentId),
    ...options,
  });
}

export function useAddWorklog(
  options?: Omit<UseMutationOptions<WorklogEntry, ApiClientError, { incidentId: string; data: WorklogEntryFormValues }>, 'mutationFn'>,
) {
  return useMutation<WorklogEntry, ApiClientError, { incidentId: string; data: WorklogEntryFormValues }>({
    mutationFn: addWorklog,
    ...options,
  });
}
