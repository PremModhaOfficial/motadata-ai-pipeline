// [traces-to: FE-INC-05.3]
import { useQuery, useMutation, type UseQueryOptions, type UseMutationOptions } from '@tanstack/react-query';
import { apiClient } from '@/services/api-client';
import type { ApiClientError } from '@/types/api';
import type { EscalationRule, EscalationRuleListResponse, EscalationRuleFormValues } from '../types';

export const escalationKeys = {
  all: ['escalation-rules'] as const,
  lists: () => [...escalationKeys.all, 'list'] as const,
  detail: (id: string) => [...escalationKeys.all, 'detail', id] as const,
};

async function fetchEscalationRules(): Promise<EscalationRuleListResponse> {
  return apiClient.get<EscalationRuleListResponse>('/v1/escalation-rules');
}

async function fetchEscalationRule(id: string): Promise<EscalationRule> {
  return apiClient.get<EscalationRule>(`/v1/escalation-rules/${id}`);
}

async function createEscalationRule(data: EscalationRuleFormValues): Promise<EscalationRule> {
  return apiClient.post<EscalationRule>('/v1/escalation-rules', data);
}

async function updateEscalationRule(args: { id: string; data: EscalationRuleFormValues }): Promise<EscalationRule> {
  return apiClient.patch<EscalationRule>(`/v1/escalation-rules/${args.id}`, args.data);
}

async function deleteEscalationRule(id: string): Promise<void> {
  return apiClient.delete<void>(`/v1/escalation-rules/${id}`);
}

export function useEscalationRules(
  options?: Omit<UseQueryOptions<EscalationRuleListResponse, ApiClientError>, 'queryKey' | 'queryFn'>,
) {
  return useQuery<EscalationRuleListResponse, ApiClientError>({
    queryKey: escalationKeys.lists(),
    queryFn: fetchEscalationRules,
    staleTime: 120_000,
    gcTime: 300_000,
    ...options,
  });
}

export function useEscalationRule(
  id: string,
  options?: Omit<UseQueryOptions<EscalationRule, ApiClientError>, 'queryKey' | 'queryFn'>,
) {
  return useQuery<EscalationRule, ApiClientError>({
    queryKey: escalationKeys.detail(id),
    queryFn: () => fetchEscalationRule(id),
    staleTime: 120_000,
    gcTime: 300_000,
    enabled: Boolean(id),
    ...options,
  });
}

export function useCreateEscalationRule(
  options?: Omit<UseMutationOptions<EscalationRule, ApiClientError, EscalationRuleFormValues>, 'mutationFn'>,
) {
  return useMutation<EscalationRule, ApiClientError, EscalationRuleFormValues>({
    mutationFn: createEscalationRule,
    ...options,
  });
}

export function useUpdateEscalationRule(
  options?: Omit<UseMutationOptions<EscalationRule, ApiClientError, { id: string; data: EscalationRuleFormValues }>, 'mutationFn'>,
) {
  return useMutation<EscalationRule, ApiClientError, { id: string; data: EscalationRuleFormValues }>({
    mutationFn: updateEscalationRule,
    ...options,
  });
}

export function useDeleteEscalationRule(
  options?: Omit<UseMutationOptions<void, ApiClientError, string>, 'mutationFn'>,
) {
  return useMutation<void, ApiClientError, string>({
    mutationFn: deleteEscalationRule,
    ...options,
  });
}
