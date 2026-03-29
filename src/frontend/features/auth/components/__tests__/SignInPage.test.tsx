// [traces-to: FE-FND-01.1]
import { render, screen } from '@testing-library/react';
import { describe, it, expect, vi, beforeEach } from 'vitest';
import React from 'react';
import { MemoryRouter } from 'react-router-dom';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { I18nextProvider } from 'react-i18next';
import i18n from '@/test/i18n-test';
import { Provider as ReduxProvider } from 'react-redux';
import { configureStore } from '@reduxjs/toolkit';

const mockNavigate = vi.fn();
vi.mock('react-router-dom', async () => {
  const actual = await vi.importActual('react-router-dom');
  return { ...actual, useNavigate: () => mockNavigate };
});

const mockMutate = vi.fn();
vi.mock('@/features/auth/services/auth-api', () => ({
  useSignIn: () => ({
    mutate: mockMutate,
    isPending: false,
    isError: false,
    error: null,
  }),
}));

vi.mock('@/services/api-client', () => ({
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

describe('SignInPage', () => {
  beforeEach(() => { vi.clearAllMocks(); });

  it('renders sign in form with email and password inputs', async () => {
    const SignInPage = (await import('@/features/auth/pages/SignInPage')).default;
    renderWithProviders(<SignInPage />);
    expect(screen.getByRole('textbox')).toBeInTheDocument();
    expect(screen.getByLabelText(/email/i)).toBeInTheDocument();
  });

  it('renders submit button', async () => {
    const SignInPage = (await import('@/features/auth/pages/SignInPage')).default;
    renderWithProviders(<SignInPage />);
    expect(screen.getByRole('button', { name: /sign|submit/i })).toBeInTheDocument();
  });

  it('renders password reset link', async () => {
    const SignInPage = (await import('@/features/auth/pages/SignInPage')).default;
    renderWithProviders(<SignInPage />);
    expect(screen.getByRole('link')).toBeInTheDocument();
  });

  it('has a password input field', async () => {
    const SignInPage = (await import('@/features/auth/pages/SignInPage')).default;
    const { container } = renderWithProviders(<SignInPage />);
    const passwordInput = container.querySelector('input[type="password"]');
    expect(passwordInput).toBeInTheDocument();
  });
});
