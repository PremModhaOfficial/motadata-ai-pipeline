// [traces-to: EP-FND-06]
import React from 'react';
import { describe, it, expect, vi } from 'vitest';
import { render, screen } from '@testing-library/react';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { MemoryRouter } from 'react-router-dom';
import { I18nextProvider } from 'react-i18next';
import i18n from '@/test/i18n-test';

vi.mock('../../services/notification-hooks', () => ({
  useSMTPConfig: vi.fn(() => ({
    data: {
      id: '1',
      host: 'smtp.example.com',
      port: 587,
      username: 'user@example.com',
      password: 'secret',
      sender_email: 'noreply@example.com',
      sender_name: 'Motadata',
      use_tls: true,
      enabled: true,
      updated_at: '2026-01-01T00:00:00Z',
    },
    isLoading: false,
  })),
  useUpdateSMTPConfig: vi.fn(() => ({
    mutate: vi.fn(),
    isPending: false,
    isError: false,
    isSuccess: false,
  })),
  notificationKeys: {
    all: ['notifications'] as const,
    smtp: () => ['notifications', 'smtp'] as const,
  },
}));

import { SMTPConfigForm } from '../SMTPConfigForm';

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

describe('SMTPConfigForm', () => {
  it('renders SMTP config fields', () => {
    render(<SMTPConfigForm />, { wrapper: createWrapper() });
    expect(screen.getByLabelText(/host/i)).toBeInTheDocument();
    expect(screen.getByLabelText(/port/i)).toBeInTheDocument();
    expect(screen.getByLabelText(/username/i)).toBeInTheDocument();
    expect(screen.getByLabelText(/password/i)).toBeInTheDocument();
  });

  it('populates fields with existing data', () => {
    render(<SMTPConfigForm />, { wrapper: createWrapper() });
    expect(screen.getByDisplayValue('smtp.example.com')).toBeInTheDocument();
    expect(screen.getByDisplayValue('587')).toBeInTheDocument();
  });

  it('renders save button', () => {
    render(<SMTPConfigForm />, { wrapper: createWrapper() });
    expect(screen.getByRole('button', { name: /save/i })).toBeInTheDocument();
  });
});
