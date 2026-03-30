// [traces-to: EP-FND-07]
import React from 'react';
import { describe, it, expect, vi } from 'vitest';
import { render, screen } from '@testing-library/react';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { MemoryRouter } from 'react-router-dom';
import { I18nextProvider } from 'react-i18next';
import i18n from '@/test/i18n-test';

vi.mock('../../services/settings-hooks', () => ({
  useAccountSettings: vi.fn(() => ({
    data: {
      id: '1',
      account_name: 'Acme Corp',
      timezone: 'Asia/Kolkata',
      date_format: 'DD/MM/YYYY',
      language: 'en',
      number_format: '1,234.56',
      currency: 'USD',
      updated_at: '2026-01-01T00:00:00Z',
    },
    isLoading: false,
  })),
  useUpdateAccountSettings: vi.fn(() => ({
    mutate: vi.fn(),
    isPending: false,
    isError: false,
    isSuccess: false,
  })),
  settingsKeys: {
    all: ['settings'] as const,
    account: () => ['settings', 'account'] as const,
  },
}));

import { AccountInfoForm } from '../AccountInfoForm';

function createWrapper() {
  const queryClient = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  return function Wrapper({ children }: { children: React.ReactNode }) {
    return (
      <QueryClientProvider client={queryClient}>
        <I18nextProvider i18n={i18n}>
          <MemoryRouter>{children}</MemoryRouter>
        </I18nextProvider>
      </QueryClientProvider>
    );
  };
}

describe('AccountInfoForm', () => {
  it('renders account info fields', () => {
    render(<AccountInfoForm />, { wrapper: createWrapper() });
    expect(screen.getByDisplayValue('Acme Corp')).toBeInTheDocument();
    expect(screen.getByDisplayValue('Asia/Kolkata')).toBeInTheDocument();
  });

  it('renders save button', () => {
    render(<AccountInfoForm />, { wrapper: createWrapper() });
    expect(screen.getByRole('button', { name: /save/i })).toBeInTheDocument();
  });

  it('renders date format select', () => {
    render(<AccountInfoForm />, { wrapper: createWrapper() });
    expect(screen.getByDisplayValue('DD/MM/YYYY')).toBeInTheDocument();
  });
});
