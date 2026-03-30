// [traces-to: FE-INC-04.4]
import { useQuery, useMutation, type UseQueryOptions, type UseMutationOptions } from '@tanstack/react-query';
import { apiClient } from '@/services/api-client';
import type { ApiClientError } from '@/types/api';
import type { IncidentTask, TaskFormValues, TaskStatus } from '../types';

export const taskKeys = {
  all: (incidentId: string) => ['incidents', incidentId, 'tasks'] as const,
};

async function fetchTasks(incidentId: string): Promise<IncidentTask[]> {
  return apiClient.get<IncidentTask[]>(`/v1/incidents/${incidentId}/tasks`);
}

async function createTask(args: { incidentId: string; data: TaskFormValues }): Promise<IncidentTask> {
  return apiClient.post<IncidentTask>(`/v1/incidents/${args.incidentId}/tasks`, args.data);
}

async function updateTaskStatus(args: { incidentId: string; taskId: string; status: TaskStatus }): Promise<IncidentTask> {
  return apiClient.patch<IncidentTask>(`/v1/incidents/${args.incidentId}/tasks/${args.taskId}/status`, { status: args.status });
}

async function deleteTask(args: { incidentId: string; taskId: string }): Promise<void> {
  return apiClient.delete<void>(`/v1/incidents/${args.incidentId}/tasks/${args.taskId}`);
}

export function useTasks(
  incidentId: string,
  options?: Omit<UseQueryOptions<IncidentTask[], ApiClientError>, 'queryKey' | 'queryFn'>,
) {
  return useQuery<IncidentTask[], ApiClientError>({
    queryKey: taskKeys.all(incidentId),
    queryFn: () => fetchTasks(incidentId),
    staleTime: 15_000,
    gcTime: 120_000,
    enabled: Boolean(incidentId),
    ...options,
  });
}

export function useCreateTask(
  options?: Omit<UseMutationOptions<IncidentTask, ApiClientError, { incidentId: string; data: TaskFormValues }>, 'mutationFn'>,
) {
  return useMutation<IncidentTask, ApiClientError, { incidentId: string; data: TaskFormValues }>({
    mutationFn: createTask,
    ...options,
  });
}

export function useUpdateTaskStatus(
  options?: Omit<UseMutationOptions<IncidentTask, ApiClientError, { incidentId: string; taskId: string; status: TaskStatus }>, 'mutationFn'>,
) {
  return useMutation<IncidentTask, ApiClientError, { incidentId: string; taskId: string; status: TaskStatus }>({
    mutationFn: updateTaskStatus,
    ...options,
  });
}

export function useDeleteTask(
  options?: Omit<UseMutationOptions<void, ApiClientError, { incidentId: string; taskId: string }>, 'mutationFn'>,
) {
  return useMutation<void, ApiClientError, { incidentId: string; taskId: string }>({
    mutationFn: deleteTask,
    ...options,
  });
}
