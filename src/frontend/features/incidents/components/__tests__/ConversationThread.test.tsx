// [traces-to: FE-INC-04.1]
import { render, screen, fireEvent } from '@testing-library/react';
import { describe, it, expect, vi, beforeEach } from 'vitest';
import React from 'react';
import { I18nextProvider } from 'react-i18next';
import i18n from '@/test/i18n-test';
import { ConversationThread } from '../ConversationThread';
import type { ConversationEntry } from '../../types';

const mockEntries: ConversationEntry[] = [
  {
    id: 'c1',
    incident_id: 'inc-1',
    author_id: 'u1',
    author_name: 'Alice',
    body: 'This needs urgent attention',
    visibility: 'public',
    created_at: '2026-03-01T10:00:00Z',
    updated_at: '2026-03-01T10:00:00Z',
  },
  {
    id: 'c2',
    incident_id: 'inc-1',
    author_id: 'u2',
    author_name: 'Bob',
    body: 'Internal note: escalated to L2',
    visibility: 'private',
    created_at: '2026-03-01T11:00:00Z',
    updated_at: '2026-03-01T11:00:00Z',
  },
];

function renderWithI18n(ui: React.ReactElement) {
  return render(<I18nextProvider i18n={i18n}>{ui}</I18nextProvider>);
}

describe('ConversationThread', () => {
  beforeEach(() => { vi.clearAllMocks(); });

  it('renders empty state when no entries', () => {
    renderWithI18n(<ConversationThread entries={[]} />);
    expect(screen.getByText('collaboration.no_conversations')).toBeInTheDocument();
  });

  it('renders loading skeletons when isLoading', () => {
    const { container } = renderWithI18n(<ConversationThread isLoading />);
    expect(container.querySelector('[aria-busy="true"]')).toBeInTheDocument();
  });

  it('renders conversation entries with author names', () => {
    renderWithI18n(<ConversationThread entries={mockEntries} />);
    expect(screen.getByText('Alice')).toBeInTheDocument();
    expect(screen.getByText('Bob')).toBeInTheDocument();
  });

  it('renders message bodies', () => {
    renderWithI18n(<ConversationThread entries={mockEntries} />);
    expect(screen.getByText('This needs urgent attention')).toBeInTheDocument();
    expect(screen.getByText('Internal note: escalated to L2')).toBeInTheDocument();
  });

  it('shows visibility badges', () => {
    renderWithI18n(<ConversationThread entries={mockEntries} />);
    expect(screen.getByText('collaboration.visibility_public')).toBeInTheDocument();
    expect(screen.getByText('collaboration.visibility_private')).toBeInTheDocument();
  });

  it('shows delete button only for current user entries', () => {
    const onDelete = vi.fn();
    renderWithI18n(
      <ConversationThread entries={mockEntries} currentUserId="u1" onDelete={onDelete} />,
    );
    const deleteButtons = screen.getAllByText('collaboration.delete');
    expect(deleteButtons).toHaveLength(1);
    fireEvent.click(deleteButtons[0]!);
    expect(onDelete).toHaveBeenCalledWith('c1');
  });

  it('has log role for accessibility', () => {
    renderWithI18n(<ConversationThread entries={mockEntries} />);
    expect(screen.getByRole('log')).toBeInTheDocument();
  });
});
