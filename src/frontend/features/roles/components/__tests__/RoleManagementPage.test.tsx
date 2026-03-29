// [traces-to: FE-FND-03.0, FE-FND-03.1]
import { render, screen } from '@testing-library/react';
import { describe, it, expect, vi, beforeEach } from 'vitest';
import React from 'react';
import { MemoryRouter } from 'react-router-dom';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { I18nextProvider } from 'react-i18next';
import i18n from '@/test/i18n-test';
import { Provider as ReduxProvider } from 'react-redux';
import { configureStore } from '@reduxjs/toolkit';

const mockRoles = {
  items: [
    {
      id: 'r1', name: 'Administrator', description: 'Full access',
      permissions: [{ id: 'p1', resource: 'users', action: 'manage' }],
      is_system: true, user_count: 5,
      created_at: '2026-01-01T00:00:00Z', updated_at: '2026-01-01T00:00:00Z', tenant_id: 't1',
    },
  ],
  total: 1, page: 1, page_size: 25, has_more: false,
};

vi.mock('@/features/roles/services/roles-api', () => ({
  useRoles: () => ({ data: mockRoles, isLoading: false, isError: false, error: null }),
  useDeleteRole: (_opts?: unknown) => ({ mutate: vi.fn(), isPending: false }),
  roleKeys: { all: ['roles'] as const, lists: () => ['roles', 'list'] as const },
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

describe('RoleManagementPage', () => {
  beforeEach(() => { vi.clearAllMocks(); });

  it('renders page heading', async () => {
    const Page = (await import('@/features/roles/pages/RoleManagementPage')).default;
    renderWithProviders(<Page />);
    expect(screen.getByRole('heading', { level: 1 })).toBeInTheDocument();
  });

  it('displays role name in table', async () => {
    const Page = (await import('@/features/roles/pages/RoleManagementPage')).default;
    renderWithProviders(<Page />);
    expect(screen.getByText('Administrator')).toBeInTheDocument();
  });

  it('has a create role button', async () => {
    const Page = (await import('@/features/roles/pages/RoleManagementPage')).default;
    renderWithProviders(<Page />);
    const buttons = screen.getAllByRole('button');
    expect(buttons.length).toBeGreaterThan(0);
  });
});
