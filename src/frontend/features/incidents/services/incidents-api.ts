// [traces-to: FE-INC-01.1, FE-INC-01.2, FE-INC-01.3]
import { useQuery, useMutation, type UseQueryOptions, type UseMutationOptions } from '@tanstack/react-query';
import { apiClient } from '@/services/api-client';
import type { ApiClientError } from '@/types/api';
import type {
  Incident,
  IncidentListResponse,
  IncidentCreateFormValues,
  IncidentEditFormValues,
  IncidentStatus,
  AuditEntry,
} from '../types';

export const incidentKeys = {
  all: ['incidents'] as const,
  lists: () => [...incidentKeys.all, 'list'] as const,
  list: (filters: Record<string, unknown>) => [...incidentKeys.lists(), filters] as const,
  details: () => [...incidentKeys.all, 'detail'] as const,
  detail: (id: string) => [...incidentKeys.details(), id] as const,
  audit: (id: string) => [...incidentKeys.detail(id), 'audit'] as const,
};

async function fetchIncidents(params?: Record<string, unknown>): Promise<IncidentListResponse> {
  const query = params ? `?${new URLSearchParams(params as Record<string, string>).toString()}` : '';
  return apiClient.get<IncidentListResponse>(`/v1/incidents${query}`);
}

async function fetchIncident(id: string): Promise<Incident> {
  return apiClient.get<Incident>(`/v1/incidents/${id}`);
}

async function createIncident(data: IncidentCreateFormValues): Promise<Incident> {
  return apiClient.post<Incident>('/v1/incidents', data);
}

async function updateIncident(args: { id: string; data: IncidentEditFormValues }): Promise<Incident> {
  return apiClient.patch<Incident>(`/v1/incidents/${args.id}`, args.data);
}

async function transitionStatus(args: { id: string; status: IncidentStatus }): Promise<Incident> {
  return apiClient.post<Incident>(`/v1/incidents/${args.id}/status`, { status: args.status });
}

async function assignIncident(args: { id: string; assignee_id: string }): Promise<Incident> {
  return apiClient.post<Incident>(`/v1/incidents/${args.id}/assign`, { assignee_id: args.assignee_id });
}

async function fetchAuditTrail(incidentId: string): Promise<AuditEntry[]> {
  return apiClient.get<AuditEntry[]>(`/v1/incidents/${incidentId}/audit`);
}

export function useIncidents(
  filters?: Record<string, unknown>,
  options?: Omit<UseQueryOptions<IncidentListResponse, ApiClientError>, 'queryKey' | 'queryFn'>,
) {
  return useQuery<IncidentListResponse, ApiClientError>({
    queryKey: incidentKeys.list(filters ?? {}),
    queryFn: () => fetchIncidents(filters),
    staleTime: 15_000,
    gcTime: 120_000,
    ...options,
  });
}

export function useIncident(
  id: string,
  options?: Omit<UseQueryOptions<Incident, ApiClientError>, 'queryKey' | 'queryFn'>,
) {
  return useQuery<Incident, ApiClientError>({
    queryKey: incidentKeys.detail(id),
    queryFn: () => fetchIncident(id),
    staleTime: 10_000,
    gcTime: 120_000,
    enabled: Boolean(id),
    ...options,
  });
}

export function useAuditTrail(
  incidentId: string,
  options?: Omit<UseQueryOptions<AuditEntry[], ApiClientError>, 'queryKey' | 'queryFn'>,
) {
  return useQuery<AuditEntry[], ApiClientError>({
    queryKey: incidentKeys.audit(incidentId),
    queryFn: () => fetchAuditTrail(incidentId),
    staleTime: 30_000,
    gcTime: 120_000,
    enabled: Boolean(incidentId),
    ...options,
  });
}

export function useCreateIncident(
  options?: Omit<UseMutationOptions<Incident, ApiClientError, IncidentCreateFormValues>, 'mutationFn'>,
) {
  return useMutation<Incident, ApiClientError, IncidentCreateFormValues>({
    mutationFn: createIncident,
    ...options,
  });
}

export function useUpdateIncident(
  options?: Omit<UseMutationOptions<Incident, ApiClientError, { id: string; data: IncidentEditFormValues }>, 'mutationFn'>,
) {
  return useMutation<Incident, ApiClientError, { id: string; data: IncidentEditFormValues }>({
    mutationFn: updateIncident,
    ...options,
  });
}

export function useTransitionStatus(
  options?: Omit<UseMutationOptions<Incident, ApiClientError, { id: string; status: IncidentStatus }>, 'mutationFn'>,
) {
  return useMutation<Incident, ApiClientError, { id: string; status: IncidentStatus }>({
    mutationFn: transitionStatus,
    ...options,
  });
}

export function useAssignIncident(
  options?: Omit<UseMutationOptions<Incident, ApiClientError, { id: string; assignee_id: string }>, 'mutationFn'>,
) {
  return useMutation<Incident, ApiClientError, { id: string; assignee_id: string }>({
    mutationFn: assignIncident,
    ...options,
  });
}
