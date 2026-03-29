// [traces-to: FE-INC-04.1]
import { useQuery, useMutation, type UseQueryOptions, type UseMutationOptions } from '@tanstack/react-query';
import { apiClient } from '@/services/api-client';
import type { ApiClientError } from '@/types/api';
import type { ConversationEntry, ConversationEntryFormValues } from '../types';

export const conversationKeys = {
  all: (incidentId: string) => ['incidents', incidentId, 'conversations'] as const,
};

async function fetchConversations(incidentId: string): Promise<ConversationEntry[]> {
  return apiClient.get<ConversationEntry[]>(`/v1/incidents/${incidentId}/conversations`);
}

async function addConversation(args: { incidentId: string; data: ConversationEntryFormValues }): Promise<ConversationEntry> {
  return apiClient.post<ConversationEntry>(`/v1/incidents/${args.incidentId}/conversations`, args.data);
}

export function useConversations(
  incidentId: string,
  options?: Omit<UseQueryOptions<ConversationEntry[], ApiClientError>, 'queryKey' | 'queryFn'>,
) {
  return useQuery<ConversationEntry[], ApiClientError>({
    queryKey: conversationKeys.all(incidentId),
    queryFn: () => fetchConversations(incidentId),
    staleTime: 10_000,
    gcTime: 60_000,
    enabled: Boolean(incidentId),
    ...options,
  });
}

export function useAddConversation(
  options?: Omit<UseMutationOptions<ConversationEntry, ApiClientError, { incidentId: string; data: ConversationEntryFormValues }>, 'mutationFn'>,
) {
  return useMutation<ConversationEntry, ApiClientError, { incidentId: string; data: ConversationEntryFormValues }>({
    mutationFn: addConversation,
    ...options,
  });
}
