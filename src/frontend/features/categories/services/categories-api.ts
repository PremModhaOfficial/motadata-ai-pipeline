// [traces-to: FE-INC-02.1, FE-INC-02.2]
import { useQuery, useMutation, type UseQueryOptions, type UseMutationOptions } from '@tanstack/react-query';
import { apiClient } from '@/services/api-client';
import type { ApiClientError } from '@/types/api';
import type { Category, CategoryListResponse, CategoryNodeFormValues } from '../types';

export const categoryKeys = {
  all: ['categories'] as const,
  tree: () => [...categoryKeys.all, 'tree'] as const,
  detail: (id: string) => [...categoryKeys.all, 'detail', id] as const,
};

async function fetchCategoryTree(): Promise<Category[]> {
  return apiClient.get<Category[]>('/v1/categories/tree');
}

async function fetchCategories(): Promise<CategoryListResponse> {
  return apiClient.get<CategoryListResponse>('/v1/categories');
}

async function createCategory(data: CategoryNodeFormValues): Promise<Category> {
  return apiClient.post<Category>('/v1/categories', data);
}

async function updateCategory(args: { id: string; data: CategoryNodeFormValues }): Promise<Category> {
  return apiClient.patch<Category>(`/v1/categories/${args.id}`, args.data);
}

async function deleteCategory(id: string): Promise<void> {
  return apiClient.delete<void>(`/v1/categories/${id}`);
}

export function useCategoryTree(
  options?: Omit<UseQueryOptions<Category[], ApiClientError>, 'queryKey' | 'queryFn'>,
) {
  return useQuery<Category[], ApiClientError>({
    queryKey: categoryKeys.tree(),
    queryFn: fetchCategoryTree,
    staleTime: 120_000,
    gcTime: 300_000,
    ...options,
  });
}

export function useCategories(
  options?: Omit<UseQueryOptions<CategoryListResponse, ApiClientError>, 'queryKey' | 'queryFn'>,
) {
  return useQuery<CategoryListResponse, ApiClientError>({
    queryKey: categoryKeys.all,
    queryFn: fetchCategories,
    staleTime: 120_000,
    gcTime: 300_000,
    ...options,
  });
}

export function useCreateCategory(
  options?: Omit<UseMutationOptions<Category, ApiClientError, CategoryNodeFormValues>, 'mutationFn'>,
) {
  return useMutation<Category, ApiClientError, CategoryNodeFormValues>({
    mutationFn: createCategory,
    ...options,
  });
}

export function useUpdateCategory(
  options?: Omit<UseMutationOptions<Category, ApiClientError, { id: string; data: CategoryNodeFormValues }>, 'mutationFn'>,
) {
  return useMutation<Category, ApiClientError, { id: string; data: CategoryNodeFormValues }>({
    mutationFn: updateCategory,
    ...options,
  });
}

export function useDeleteCategory(
  options?: Omit<UseMutationOptions<void, ApiClientError, string>, 'mutationFn'>,
) {
  return useMutation<void, ApiClientError, string>({
    mutationFn: deleteCategory,
    ...options,
  });
}
