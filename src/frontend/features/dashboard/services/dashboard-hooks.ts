// [traces-to: FE-DASH-01]
import { useQuery, type UseQueryOptions } from '@tanstack/react-query';
import { apiClient } from '@/services/api-client';
import type { ApiClientError } from '@/types/api';
import type {
  DashboardStats,
  SLAComplianceStats,
  IncidentsByPriorityItem,
  IncidentsByStatusItem,
  RecentIncident,
} from '../types';

// --- Query keys ---
export const dashboardKeys = {
  all: ['dashboard'] as const,
  stats: () => [...dashboardKeys.all, 'stats'] as const,
  sla: () => [...dashboardKeys.all, 'sla'] as const,
  byPriority: () => [...dashboardKeys.all, 'by-priority'] as const,
  byStatus: () => [...dashboardKeys.all, 'by-status'] as const,
  recent: () => [...dashboardKeys.all, 'recent'] as const,
};

// --- API functions ---

async function fetchDashboardStats(): Promise<DashboardStats> {
  return apiClient.get<DashboardStats>('/v1/dashboard/stats');
}

async function fetchSLACompliance(): Promise<SLAComplianceStats> {
  return apiClient.get<SLAComplianceStats>('/v1/dashboard/sla-compliance');
}

async function fetchIncidentsByPriority(): Promise<IncidentsByPriorityItem[]> {
  return apiClient.get<IncidentsByPriorityItem[]>('/v1/dashboard/incidents-by-priority');
}

async function fetchIncidentsByStatus(): Promise<IncidentsByStatusItem[]> {
  return apiClient.get<IncidentsByStatusItem[]>('/v1/dashboard/incidents-by-status');
}

async function fetchRecentIncidents(): Promise<RecentIncident[]> {
  return apiClient.get<RecentIncident[]>('/v1/dashboard/recent-incidents');
}

// --- TanStack Query hooks ---

export function useDashboardStats(
  options?: Omit<UseQueryOptions<DashboardStats, ApiClientError>, 'queryKey' | 'queryFn'>,
) {
  return useQuery<DashboardStats, ApiClientError>({
    queryKey: dashboardKeys.stats(),
    queryFn: fetchDashboardStats,
    staleTime: 30_000,
    gcTime: 120_000,
    ...options,
  });
}

export function useSLACompliance(
  options?: Omit<UseQueryOptions<SLAComplianceStats, ApiClientError>, 'queryKey' | 'queryFn'>,
) {
  return useQuery<SLAComplianceStats, ApiClientError>({
    queryKey: dashboardKeys.sla(),
    queryFn: fetchSLACompliance,
    staleTime: 30_000,
    gcTime: 120_000,
    ...options,
  });
}

export function useIncidentsByPriority(
  options?: Omit<UseQueryOptions<IncidentsByPriorityItem[], ApiClientError>, 'queryKey' | 'queryFn'>,
) {
  return useQuery<IncidentsByPriorityItem[], ApiClientError>({
    queryKey: dashboardKeys.byPriority(),
    queryFn: fetchIncidentsByPriority,
    staleTime: 30_000,
    gcTime: 120_000,
    ...options,
  });
}

export function useIncidentsByStatus(
  options?: Omit<UseQueryOptions<IncidentsByStatusItem[], ApiClientError>, 'queryKey' | 'queryFn'>,
) {
  return useQuery<IncidentsByStatusItem[], ApiClientError>({
    queryKey: dashboardKeys.byStatus(),
    queryFn: fetchIncidentsByStatus,
    staleTime: 30_000,
    gcTime: 120_000,
    ...options,
  });
}

export function useRecentIncidents(
  options?: Omit<UseQueryOptions<RecentIncident[], ApiClientError>, 'queryKey' | 'queryFn'>,
) {
  return useQuery<RecentIncident[], ApiClientError>({
    queryKey: dashboardKeys.recent(),
    queryFn: fetchRecentIncidents,
    staleTime: 15_000,
    gcTime: 60_000,
    ...options,
  });
}
