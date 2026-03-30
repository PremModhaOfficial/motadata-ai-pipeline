// [traces-to: EP-FND-07]
import { useQuery, useMutation, type UseQueryOptions, type UseMutationOptions } from '@tanstack/react-query';
import { apiClient } from '@/services/api-client';
import type { ApiClientError } from '@/types/api';
import type { AccountSettings, AccountInfoFormValues, BrandingFormValues, BrandingSettings } from '../types';

// --- Query keys ---
export const settingsKeys = {
  all: ['settings'] as const,
  account: () => [...settingsKeys.all, 'account'] as const,
  branding: () => [...settingsKeys.all, 'branding'] as const,
};

// --- API functions ---

async function fetchAccountSettings(): Promise<AccountSettings> {
  return apiClient.get<AccountSettings>('/v1/settings/account');
}

async function updateAccountSettings(data: AccountInfoFormValues): Promise<AccountSettings> {
  return apiClient.patch<AccountSettings>('/v1/settings/account', data);
}

async function fetchBranding(): Promise<BrandingSettings> {
  return apiClient.get<BrandingSettings>('/v1/settings/branding');
}

async function updateBranding(data: BrandingFormValues): Promise<BrandingSettings> {
  return apiClient.patch<BrandingSettings>('/v1/settings/branding', data);
}

async function uploadLogo(file: File): Promise<{ logo_url: string }> {
  const formData = new FormData();
  formData.append('logo', file);
  return apiClient.postForm<{ logo_url: string }>('/v1/settings/logo', formData);
}

// --- TanStack Query hooks ---

export function useAccountSettings(
  options?: Omit<UseQueryOptions<AccountSettings, ApiClientError>, 'queryKey' | 'queryFn'>,
) {
  return useQuery<AccountSettings, ApiClientError>({
    queryKey: settingsKeys.account(),
    queryFn: fetchAccountSettings,
    staleTime: 300_000,
    gcTime: 600_000,
    ...options,
  });
}

export function useUpdateAccountSettings(
  options?: Omit<UseMutationOptions<AccountSettings, ApiClientError, AccountInfoFormValues>, 'mutationFn'>,
) {
  return useMutation<AccountSettings, ApiClientError, AccountInfoFormValues>({
    mutationFn: updateAccountSettings,
    ...options,
  });
}

export function useBranding(
  options?: Omit<UseQueryOptions<BrandingSettings, ApiClientError>, 'queryKey' | 'queryFn'>,
) {
  return useQuery<BrandingSettings, ApiClientError>({
    queryKey: settingsKeys.branding(),
    queryFn: fetchBranding,
    staleTime: 300_000,
    gcTime: 600_000,
    ...options,
  });
}

export function useUpdateBranding(
  options?: Omit<UseMutationOptions<BrandingSettings, ApiClientError, BrandingFormValues>, 'mutationFn'>,
) {
  return useMutation<BrandingSettings, ApiClientError, BrandingFormValues>({
    mutationFn: updateBranding,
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
