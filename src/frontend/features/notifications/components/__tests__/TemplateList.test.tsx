// [traces-to: EP-FND-06]
import React from 'react';
import { describe, it, expect, vi } from 'vitest';
import { render, screen } from '@testing-library/react';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { MemoryRouter } from 'react-router-dom';
import { I18nextProvider } from 'react-i18next';
import i18n from '@/test/i18n-test';

vi.mock('../../services/notification-hooks', () => ({
  useTemplates: vi.fn(() => ({
    data: {
      items: [
        {
          id: '1',
          name: 'Incident Created',
          subject: 'New Incident {{incident_id}}',
          body: 'A new incident was created.',
          event_type: 'incident_created',
          merge_fields: ['incident_id'],
          is_active: true,
          created_at: '2026-01-01T00:00:00Z',
          updated_at: '2026-01-01T00:00:00Z',
        },
        {
          id: '2',
          name: 'SLA Breach',
          subject: 'SLA Breached',
          body: 'SLA breached for incident.',
          event_type: 'sla_breached',
          merge_fields: [],
          is_active: false,
          created_at: '2026-01-01T00:00:00Z',
          updated_at: '2026-01-01T00:00:00Z',
        },
      ],
      total: 2,
    },
    isLoading: false,
    isError: false,
  })),
  useDeleteTemplate: vi.fn(() => ({
    mutate: vi.fn(),
    isPending: false,
  })),
  notificationKeys: {
    all: ['notifications'] as const,
    templates: () => ['notifications', 'templates'] as const,
  },
}));

import { TemplateList } from '../TemplateList';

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

describe('TemplateList', () => {
  it('renders template rows', () => {
    render(<TemplateList />, { wrapper: createWrapper() });
    expect(screen.getByText('Incident Created')).toBeInTheDocument();
    expect(screen.getByText('SLA Breach')).toBeInTheDocument();
  });

  it('shows edit and delete buttons', () => {
    render(<TemplateList />, { wrapper: createWrapper() });
    const editButtons = screen.getAllByRole('button', { name: /edit/i });
    const deleteButtons = screen.getAllByRole('button', { name: /delete/i });
    expect(editButtons).toHaveLength(2);
    expect(deleteButtons).toHaveLength(2);
  });
});
