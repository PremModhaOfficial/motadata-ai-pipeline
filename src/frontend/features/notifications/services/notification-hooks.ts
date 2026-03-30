// [traces-to: EP-FND-06]
import { useQuery, useMutation, type UseQueryOptions, type UseMutationOptions } from '@tanstack/react-query';
import { apiClient } from '@/services/api-client';
import type { ApiClientError } from '@/types/api';
import type {
  SMTPConfig,
  SMTPConfigFormValues,
  SMTPTestResult,
  EmailTemplate,
  TemplateListResponse,
  TemplateFormValues,
  DeliveryLogResponse,
} from '../types';

// --- Query keys ---
export const notificationKeys = {
  all: ['notifications'] as const,
  smtp: () => [...notificationKeys.all, 'smtp'] as const,
  templates: () => [...notificationKeys.all, 'templates'] as const,
  templateList: (filters: Record<string, unknown>) => [...notificationKeys.templates(), filters] as const,
  template: (id: string) => [...notificationKeys.templates(), id] as const,
  deliveryLog: (filters: Record<string, unknown>) => [...notificationKeys.all, 'delivery-log', filters] as const,
};

// --- API functions ---

async function fetchSMTPConfig(): Promise<SMTPConfig> {
  return apiClient.get<SMTPConfig>('/v1/notifications/smtp');
}

async function updateSMTPConfig(data: SMTPConfigFormValues): Promise<SMTPConfig> {
  return apiClient.put<SMTPConfig>('/v1/notifications/smtp', data);
}

async function testSMTPConnection(): Promise<SMTPTestResult> {
  return apiClient.post<SMTPTestResult>('/v1/notifications/smtp/test', {});
}

async function fetchTemplates(params?: Record<string, unknown>): Promise<TemplateListResponse> {
  const query = params ? `?${new URLSearchParams(params as Record<string, string>).toString()}` : '';
  return apiClient.get<TemplateListResponse>(`/v1/notifications/templates${query}`);
}

async function fetchTemplate(id: string): Promise<EmailTemplate> {
  return apiClient.get<EmailTemplate>(`/v1/notifications/templates/${id}`);
}

async function createTemplate(data: TemplateFormValues): Promise<EmailTemplate> {
  return apiClient.post<EmailTemplate>('/v1/notifications/templates', data);
}

async function updateTemplate(args: { id: string; data: TemplateFormValues }): Promise<EmailTemplate> {
  return apiClient.put<EmailTemplate>(`/v1/notifications/templates/${args.id}`, args.data);
}

async function deleteTemplate(id: string): Promise<void> {
  return apiClient.delete<void>(`/v1/notifications/templates/${id}`);
}

async function fetchDeliveryLog(params?: Record<string, unknown>): Promise<DeliveryLogResponse> {
  const query = params ? `?${new URLSearchParams(params as Record<string, string>).toString()}` : '';
  return apiClient.get<DeliveryLogResponse>(`/v1/notifications/delivery-log${query}`);
}

// --- TanStack Query hooks ---

export function useSMTPConfig(
  options?: Omit<UseQueryOptions<SMTPConfig, ApiClientError>, 'queryKey' | 'queryFn'>,
) {
  return useQuery<SMTPConfig, ApiClientError>({
    queryKey: notificationKeys.smtp(),
    queryFn: fetchSMTPConfig,
    staleTime: 300_000,
    gcTime: 600_000,
    ...options,
  });
}

export function useUpdateSMTPConfig(
  options?: Omit<UseMutationOptions<SMTPConfig, ApiClientError, SMTPConfigFormValues>, 'mutationFn'>,
) {
  return useMutation<SMTPConfig, ApiClientError, SMTPConfigFormValues>({
    mutationFn: updateSMTPConfig,
    ...options,
  });
}

export function useTestSMTP(
  options?: Omit<UseMutationOptions<SMTPTestResult, ApiClientError, void>, 'mutationFn'>,
) {
  return useMutation<SMTPTestResult, ApiClientError, void>({
    mutationFn: testSMTPConnection,
    ...options,
  });
}

export function useTemplates(
  filters?: Record<string, unknown>,
  options?: Omit<UseQueryOptions<TemplateListResponse, ApiClientError>, 'queryKey' | 'queryFn'>,
) {
  return useQuery<TemplateListResponse, ApiClientError>({
    queryKey: notificationKeys.templateList(filters ?? {}),
    queryFn: () => fetchTemplates(filters),
    staleTime: 30_000,
    gcTime: 300_000,
    ...options,
  });
}

export function useTemplate(
  id: string,
  options?: Omit<UseQueryOptions<EmailTemplate, ApiClientError>, 'queryKey' | 'queryFn'>,
) {
  return useQuery<EmailTemplate, ApiClientError>({
    queryKey: notificationKeys.template(id),
    queryFn: () => fetchTemplate(id),
    staleTime: 30_000,
    gcTime: 300_000,
    enabled: Boolean(id),
    ...options,
  });
}

export function useCreateTemplate(
  options?: Omit<UseMutationOptions<EmailTemplate, ApiClientError, TemplateFormValues>, 'mutationFn'>,
) {
  return useMutation<EmailTemplate, ApiClientError, TemplateFormValues>({
    mutationFn: createTemplate,
    ...options,
  });
}

export function useUpdateTemplate(
  options?: Omit<UseMutationOptions<EmailTemplate, ApiClientError, { id: string; data: TemplateFormValues }>, 'mutationFn'>,
) {
  return useMutation<EmailTemplate, ApiClientError, { id: string; data: TemplateFormValues }>({
    mutationFn: updateTemplate,
    ...options,
  });
}

export function useDeleteTemplate(
  options?: Omit<UseMutationOptions<void, ApiClientError, string>, 'mutationFn'>,
) {
  return useMutation<void, ApiClientError, string>({
    mutationFn: deleteTemplate,
    ...options,
  });
}

export function useDeliveryLog(
  filters?: Record<string, unknown>,
  options?: Omit<UseQueryOptions<DeliveryLogResponse, ApiClientError>, 'queryKey' | 'queryFn'>,
) {
  return useQuery<DeliveryLogResponse, ApiClientError>({
    queryKey: notificationKeys.deliveryLog(filters ?? {}),
    queryFn: () => fetchDeliveryLog(filters),
    staleTime: 30_000,
    gcTime: 300_000,
    ...options,
  });
}
