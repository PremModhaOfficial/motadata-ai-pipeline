// [traces-to: FE-INC-05.0, FE-INC-05.1, FE-INC-05.3]
import { render, screen } from '@testing-library/react';
import { describe, it, expect, vi, beforeEach } from 'vitest';
import React from 'react';
import { MemoryRouter } from 'react-router-dom';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { I18nextProvider } from 'react-i18next';
import i18n from '@/test/i18n-test';
import { Provider as ReduxProvider } from 'react-redux';
import { configureStore } from '@reduxjs/toolkit';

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

describe('SLAConfigPage', () => {
  beforeEach(() => { vi.clearAllMocks(); });

  it('renders SLA page heading', async () => {
    const Page = (await import('@/features/sla/pages/SLAConfigPage')).default;
    renderWithProviders(<Page />);
    expect(screen.getByRole('heading', { level: 1 })).toBeInTheDocument();
  });

  it('renders page content', async () => {
    const Page = (await import('@/features/sla/pages/SLAConfigPage')).default;
    const { container } = renderWithProviders(<Page />);
    // SLA page should render content sections
    expect(container.querySelector('.mdt-p-6')).toBeInTheDocument();
  });
});
