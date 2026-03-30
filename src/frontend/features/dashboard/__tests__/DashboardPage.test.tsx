// [traces-to: dashboard]
import { render, screen } from '@testing-library/react';
import { describe, it, expect, vi, beforeEach } from 'vitest';
import React from 'react';
import { MemoryRouter } from 'react-router-dom';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { I18nextProvider } from 'react-i18next';
import i18n from '@/test/i18n-test';
import { Provider as ReduxProvider } from 'react-redux';
import { configureStore } from '@reduxjs/toolkit';

const mockIncidents = {
  items: [
    {
      id: 'inc-1', title: 'Test incident', description: 'Test',
      status: 'open' as const, priority: 'high' as const,
      reporter_id: 'u1', reporter_name: 'Alice', custom_fields: {}, tags: [],
      created_at: '2026-03-01T10:00:00Z', updated_at: '2026-03-01T10:00:00Z', tenant_id: 't1',
    },
  ],
  total: 1, page: 1, page_size: 25, has_more: false,
};

vi.mock('@/features/incidents/services/incidents-api', () => ({
  useIncidents: () => ({ data: mockIncidents, isLoading: false, isError: false, error: null }),
  incidentKeys: { all: ['incidents'] },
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

  it('renders dashboard page heading', async () => {
    const Page = (await import('@/features/dashboard/pages/DashboardPage')).default;
    renderWithProviders(<Page />);
    expect(screen.getByRole('heading', { level: 1 })).toBeInTheDocument();
  });

  it('renders stat cards with counts', async () => {
    const Page = (await import('@/features/dashboard/pages/DashboardPage')).default;
    const { container } = renderWithProviders(<Page />);
    // Dashboard should render stat card elements
    const statElements = container.querySelectorAll('.mdt-rounded-lg');
    expect(statElements.length).toBeGreaterThan(0);
  });

  it('shows incident title in recent list', async () => {
    const Page = (await import('@/features/dashboard/pages/DashboardPage')).default;
    renderWithProviders(<Page />);
    expect(screen.getByText('Test incident')).toBeInTheDocument();
  });
});
