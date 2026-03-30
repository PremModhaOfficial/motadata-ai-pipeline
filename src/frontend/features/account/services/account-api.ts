// [traces-to: FE-FND-07.1, FE-FND-07.2]
import { useQuery, useMutation, type UseQueryOptions, type UseMutationOptions } from '@tanstack/react-query';
import { apiClient } from '@/services/api-client';
import type { ApiClientError } from '@/types/api';
import type { AccountSettings, BrandingFormValues, LocaleFormValues } from '../types';

export const accountKeys = {
  all: ['account'] as const,
  settings: () => [...accountKeys.all, 'settings'] as const,
};

async function fetchAccountSettings(): Promise<AccountSettings> {
  return apiClient.get<AccountSettings>('/v1/account');
}

async function updateBranding(data: BrandingFormValues): Promise<AccountSettings> {
  return apiClient.patch<AccountSettings>('/v1/branding', data);
}

async function updateLocale(data: LocaleFormValues): Promise<AccountSettings> {
  return apiClient.patch<AccountSettings>('/v1/locale', data);
}

async function uploadLogo(file: File): Promise<{ logo_url: string }> {
  // Logo upload uses FormData — goes through apiClient for consistent handling
  const formData = new FormData();
  formData.append('logo', file);
  return apiClient.postForm<{ logo_url: string }>('/v1/logo', formData);
}

export function useAccountSettings(
  options?: Omit<UseQueryOptions<AccountSettings, ApiClientError>, 'queryKey' | 'queryFn'>,
) {
  return useQuery<AccountSettings, ApiClientError>({
    queryKey: accountKeys.settings(),
    queryFn: fetchAccountSettings,
    staleTime: 300_000,
    gcTime: 600_000,
    ...options,
  });
}

export function useUpdateBranding(
  options?: Omit<UseMutationOptions<AccountSettings, ApiClientError, BrandingFormValues>, 'mutationFn'>,
) {
  return useMutation<AccountSettings, ApiClientError, BrandingFormValues>({
    mutationFn: updateBranding,
    ...options,
  });
}

export function useUpdateLocale(
  options?: Omit<UseMutationOptions<AccountSettings, ApiClientError, LocaleFormValues>, 'mutationFn'>,
) {
  return useMutation<AccountSettings, ApiClientError, LocaleFormValues>({
    mutationFn: updateLocale,
    ...options,
  });
}

export function useUploadLogo(
  options?: Omit<UseMutationOptions<{ logo_url: string }, ApiClientError, File>, 'mutationFn'>,
) {
  return useMutation<{ logo_url: string }, ApiClientError, File>({
    mutationFn: uploadLogo,
    ...options,
  });
}
