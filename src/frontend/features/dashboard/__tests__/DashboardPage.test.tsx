// [traces-to: FE-DASH-01]
import { render, screen } from '@testing-library/react';
import { describe, it, expect, vi, beforeEach } from 'vitest';
import React from 'react';
import { MemoryRouter } from 'react-router-dom';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { I18nextProvider } from 'react-i18next';
import i18n from '@/test/i18n-test';
import { Provider as ReduxProvider } from 'react-redux';
import { configureStore } from '@reduxjs/toolkit';

const mockStats = {
  total_incidents: 42,
  open_incidents: 10,
  in_progress_incidents: 8,
  resolved_incidents: 20,
  closed_incidents: 4,
  overdue_incidents: 3,
};

const mockSLA = {
  total_sla_policies: 5,
  response_met: 35,
  response_breached: 5,
  resolution_met: 30,
  resolution_breached: 10,
  compliance_percentage: 81,
};

const mockRecent = [
  { id: 'inc-1', title: 'Server outage', status: 'open', priority: 'critical', assignee_name: 'Alice', created_at: '2026-03-01T10:00:00Z' },
];

const mockByPriority = [
  { priority: 'critical', count: 5 },
  { priority: 'high', count: 12 },
  { priority: 'medium', count: 18 },
  { priority: 'low', count: 7 },
];

const mockByStatus = [
  { status: 'open', count: 10 },
  { status: 'in_progress', count: 8 },
  { status: 'resolved', count: 20 },
  { status: 'closed', count: 4 },
];

vi.mock('@/features/dashboard/services/dashboard-hooks', () => ({
  useDashboardStats: () => ({ data: mockStats, isLoading: false }),
  useSLACompliance: () => ({ data: mockSLA, isLoading: false }),
  useRecentIncidents: () => ({ data: mockRecent, isLoading: false }),
  useIncidentsByPriority: () => ({ data: mockByPriority, isLoading: false }),
  useIncidentsByStatus: () => ({ data: mockByStatus, isLoading: false }),
  dashboardKeys: { all: ['dashboard'], stats: () => ['dashboard', 'stats'] },
}));

vi.mock('react-router-dom', async () => {
  const actual = await vi.importActual('react-router-dom');
  return { ...actual, useNavigate: () => vi.fn() };
});

function createTestStore() {
  return configureStore({
    reducer: {
      auth: (state = { user: null, isAuthenticated: false, isLoading: false }) => state,
      sidebar: (state = { isCollapsed: false }) => state,
      theme: (state = { mode: 'light' }) => state,
      notifications: (state = { items: [] }) => state,
      usersUi: (state = {}) => state,
      incidentsUi: (state = {}) => state,
    },
  });
}

function renderWithProviders(ui: React.ReactElement) {
  const queryClient = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  return render(
    <ReduxProvider store={createTestStore()}>
      <QueryClientProvider client={queryClient}>
        <I18nextProvider i18n={i18n}>
          <MemoryRouter>{ui}</MemoryRouter>
        </I18nextProvider>
      </QueryClientProvider>
    </ReduxProvider>,
  );
}

describe('DashboardPage', () => {
  beforeEach(() => { vi.clearAllMocks(); });

  it('renders page title', async () => {
    const Page = (await import('@/features/dashboard/pages/DashboardPage')).default;
    renderWithProviders(<Page />);
    expect(screen.getByRole('heading', { level: 1 })).toBeInTheDocument();
  });

  it('renders stat cards with values', async () => {
    const Page = (await import('@/features/dashboard/pages/DashboardPage')).default;
    renderWithProviders(<Page />);
    // Values may appear in both stat cards and status chart, so use getAllByText
    expect(screen.getAllByText('10').length).toBeGreaterThanOrEqual(1); // open
    expect(screen.getAllByText('8').length).toBeGreaterThanOrEqual(1); // in_progress
    expect(screen.getAllByText('20').length).toBeGreaterThanOrEqual(1); // resolved
    expect(screen.getByText('3')).toBeInTheDocument(); // overdue (unique)
  });

  it('renders SLA compliance percentage', async () => {
    const Page = (await import('@/features/dashboard/pages/DashboardPage')).default;
    renderWithProviders(<Page />);
    expect(screen.getByText('81%')).toBeInTheDocument();
  });

  it('renders recent incidents table', async () => {
    const Page = (await import('@/features/dashboard/pages/DashboardPage')).default;
    renderWithProviders(<Page />);
    expect(screen.getByText('Server outage')).toBeInTheDocument();
  });

  it('renders priority chart labels', async () => {
    const Page = (await import('@/features/dashboard/pages/DashboardPage')).default;
    renderWithProviders(<Page />);
    expect(screen.getByText('5')).toBeInTheDocument(); // critical count
    expect(screen.getByText('12')).toBeInTheDocument(); // high count
    expect(screen.getByText('18')).toBeInTheDocument(); // medium count
    expect(screen.getByText('7')).toBeInTheDocument(); // low count
  });
});
