// [traces-to: FE-INC-03.1, FE-INC-03.2]
import { render, screen } from '@testing-library/react';
import { describe, it, expect, vi, beforeEach } from 'vitest';
import React from 'react';
import { MemoryRouter } from 'react-router-dom';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { I18nextProvider } from 'react-i18next';
import i18n from '@/test/i18n-test';
import { Provider as ReduxProvider } from 'react-redux';
import { configureStore } from '@reduxjs/toolkit';

const mockFields = {
  items: [
    {
      id: 'cf-1', name: 'severity_level', type: 'dropdown' as const,
      label: 'Severity Level', required: true,
      options: [{ value: 'low', label: 'Low', sort_order: 0 }],
      visibility: 'visible' as const, mandatory_rules: [], sort_order: 0,
      created_at: '2026-01-01T00:00:00Z', updated_at: '2026-01-01T00:00:00Z', tenant_id: 't1',
    },
  ],
  total: 1,
};

vi.mock('@/features/custom-fields/services/custom-fields-api', () => ({
  useCustomFields: () => ({ data: mockFields, isLoading: false, isError: false, error: null }),
  useDeleteCustomField: () => ({ mutate: vi.fn(), isPending: false }),
  customFieldKeys: { all: ['custom-fields'], lists: () => ['custom-fields', 'list'] },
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

describe('CustomFieldManagementPage', () => {
  beforeEach(() => { vi.clearAllMocks(); });

  it('renders page heading', async () => {
    const Page = (await import('@/features/custom-fields/pages/CustomFieldManagementPage')).default;
    renderWithProviders(<Page />);
    expect(screen.getByRole('heading', { level: 1 })).toBeInTheDocument();
  });

  it('displays custom field label', async () => {
    const Page = (await import('@/features/custom-fields/pages/CustomFieldManagementPage')).default;
    renderWithProviders(<Page />);
    expect(screen.getByText('Severity Level')).toBeInTheDocument();
  });

  it('has buttons', async () => {
    const Page = (await import('@/features/custom-fields/pages/CustomFieldManagementPage')).default;
    renderWithProviders(<Page />);
    const buttons = screen.getAllByRole('button');
    expect(buttons.length).toBeGreaterThan(0);
  });
});
