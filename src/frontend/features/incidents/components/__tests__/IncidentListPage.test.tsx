// [traces-to: FE-INC-01.1, FE-INC-01.2]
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
      id: 'inc-1', title: 'Server is down', description: 'Not responding',
      status: 'open' as const, priority: 'critical' as const,
      assignee_name: 'Bob', reporter_id: 'u1', reporter_name: 'Alice',
      custom_fields: {}, tags: [],
      created_at: '2026-03-01T10:00:00Z', updated_at: '2026-03-01T10:00:00Z', tenant_id: 't1',
    },
  ],
  total: 1, page: 1, page_size: 25, has_more: false,
};

vi.mock('@/features/incidents/services/incidents-api', () => ({
  useIncidents: () => ({ data: mockIncidents, isLoading: false, isError: false, error: null }),
  incidentKeys: { all: ['incidents'], lists: () => ['incidents', 'list'], list: (f: unknown) => ['incidents', 'list', f] },
}));

const mockNavigate = vi.fn();
vi.mock('react-router-dom', async () => {
  const actual = await vi.importActual('react-router-dom');
  return { ...actual, useNavigate: () => mockNavigate };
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

describe('IncidentListPage', () => {
  beforeEach(() => { vi.clearAllMocks(); });

  it('renders page heading', async () => {
    const Page = (await import('@/features/incidents/pages/IncidentListPage')).default;
    renderWithProviders(<Page />);
    expect(screen.getByRole('heading', { level: 1 })).toBeInTheDocument();
  });

  it('displays incident title in table', async () => {
    const Page = (await import('@/features/incidents/pages/IncidentListPage')).default;
    renderWithProviders(<Page />);
    expect(screen.getByText('Server is down')).toBeInTheDocument();
  });

  it('has a create incident button', async () => {
    const Page = (await import('@/features/incidents/pages/IncidentListPage')).default;
    renderWithProviders(<Page />);
    expect(screen.getByRole('button', { name: /create/i })).toBeInTheDocument();
  });

  it('shows search input', async () => {
    const Page = (await import('@/features/incidents/pages/IncidentListPage')).default;
    renderWithProviders(<Page />);
    expect(screen.getByRole('searchbox')).toBeInTheDocument();
  });
});
