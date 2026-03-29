// [traces-to: notification-service UI]
import { render, screen } from '@testing-library/react';
import { describe, it, expect, vi, beforeEach } from 'vitest';
import React from 'react';
import { MemoryRouter } from 'react-router-dom';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { I18nextProvider } from 'react-i18next';
import i18n from '@/test/i18n-test';
import { Provider as ReduxProvider } from 'react-redux';
import { configureStore } from '@reduxjs/toolkit';

vi.mock('@/services/api-client', () => ({
  apiClient: {
    get: vi.fn().mockResolvedValue({
      items: [
        { id: 'np1', channel: 'email', event_type: 'incident_created', enabled: true },
        { id: 'np2', channel: 'in_app', event_type: 'incident_created', enabled: false },
      ],
    }),
    post: vi.fn().mockResolvedValue({}),
    patch: vi.fn().mockResolvedValue({}),
  },
  setAccessToken: vi.fn(),
  getAccessToken: vi.fn(),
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

describe('NotificationSettingsPage', () => {
  beforeEach(() => { vi.clearAllMocks(); });

  it('renders notification page heading', async () => {
    const Page = (await import('@/features/notifications/pages/NotificationSettingsPage')).default;
    renderWithProviders(<Page />);
    expect(screen.getByRole('heading', { level: 1 })).toBeInTheDocument();
  });

  it('renders the page container', async () => {
    const Page = (await import('@/features/notifications/pages/NotificationSettingsPage')).default;
    const { container } = renderWithProviders(<Page />);
    expect(container.querySelector('.mdt-p-6')).toBeInTheDocument();
  });
});
