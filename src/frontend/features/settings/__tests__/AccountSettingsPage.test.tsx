// [traces-to: FE-FND-07.1, FE-FND-07.2]
import { render, screen } from '@testing-library/react';
import { describe, it, expect, vi, beforeEach } from 'vitest';
import React from 'react';
import { MemoryRouter } from 'react-router-dom';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { I18nextProvider } from 'react-i18next';
import i18n from '@/test/i18n-test';
import { Provider as ReduxProvider } from 'react-redux';
import { configureStore } from '@reduxjs/toolkit';

vi.mock('@/features/settings/services/settings-hooks', () => ({
  useAccountSettings: () => ({
    data: {
      id: 'acct-1', account_name: 'Test Org', tenant_id: 't1',
      timezone: 'UTC', date_format: 'YYYY-MM-DD', language: 'en',
      updated_at: '2026-01-01T00:00:00Z',
    },
    isLoading: false, isError: false,
  }),
  useUpdateAccountSettings: () => ({ mutate: vi.fn(), isPending: false, isError: false, isSuccess: false }),
  useBranding: () => ({ data: { logo_url: '', primary_color: '#3b82f6' }, isLoading: false }),
  useUpdateBranding: () => ({ mutate: vi.fn(), isPending: false }),
  useUploadLogo: () => ({ mutate: vi.fn(), isPending: false }),
  settingsKeys: { all: ['settings'], account: () => ['settings', 'account'] },
}));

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

describe('AccountSettingsPage', () => {
  beforeEach(() => { vi.clearAllMocks(); });

  it('renders page heading', async () => {
    const Page = (await import('@/features/settings/pages/AccountSettingsPage')).default;
    renderWithProviders(<Page />);
    expect(screen.getByRole('heading', { level: 1 })).toBeInTheDocument();
  });

  it('renders form elements', async () => {
    const Page = (await import('@/features/settings/pages/AccountSettingsPage')).default;
    renderWithProviders(<Page />);
    // Account name input should be present and pre-filled
    const inputs = screen.getAllByRole('textbox');
    expect(inputs.length).toBeGreaterThan(0);
  });
});
