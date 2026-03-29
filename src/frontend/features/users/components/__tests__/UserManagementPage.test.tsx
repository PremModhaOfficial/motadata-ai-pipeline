// [traces-to: FE-FND-02.1, FE-FND-02.2]
import { render, screen } from '@testing-library/react';
import { describe, it, expect, vi, beforeEach } from 'vitest';
import React from 'react';
import { MemoryRouter } from 'react-router-dom';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { I18nextProvider } from 'react-i18next';
import i18n from '@/test/i18n-test';
import { Provider as ReduxProvider } from 'react-redux';
import { configureStore } from '@reduxjs/toolkit';

const mockUsers = {
  items: [
    {
      id: '1', email: 'alice@example.com', first_name: 'Alice', last_name: 'Smith',
      status: 'active' as const, roles: [{ id: 'r1', name: 'Admin' }], groups: [],
      created_at: '2026-01-01T00:00:00Z', updated_at: '2026-01-01T00:00:00Z', tenant_id: 't1',
    },
  ],
  total: 1, page: 1, page_size: 25, has_more: false,
};

vi.mock('@/features/users/services/users-api', () => ({
  useUsers: () => ({ data: mockUsers, isLoading: false, isError: false, error: null }),
  userKeys: { all: ['users'], lists: () => ['users', 'list'], list: (f: unknown) => ['users', 'list', f] },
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

describe('UserManagementPage', () => {
  beforeEach(() => { vi.clearAllMocks(); });

  it('renders the page with a heading', async () => {
    const Page = (await import('@/features/users/pages/UserManagementPage')).default;
    renderWithProviders(<Page />);
    expect(screen.getByRole('heading', { level: 1 })).toBeInTheDocument();
  });

  it('displays user email in the table', async () => {
    const Page = (await import('@/features/users/pages/UserManagementPage')).default;
    renderWithProviders(<Page />);
    expect(screen.getByText('alice@example.com')).toBeInTheDocument();
  });

  it('has a link to create user', async () => {
    const Page = (await import('@/features/users/pages/UserManagementPage')).default;
    renderWithProviders(<Page />);
    expect(screen.getByRole('link', { name: /create/i })).toBeInTheDocument();
  });

  it('shows search input', async () => {
    const Page = (await import('@/features/users/pages/UserManagementPage')).default;
    renderWithProviders(<Page />);
    expect(screen.getByRole('searchbox')).toBeInTheDocument();
  });
});
