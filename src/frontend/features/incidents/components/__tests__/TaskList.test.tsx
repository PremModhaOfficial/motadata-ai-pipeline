// [traces-to: FE-INC-04.4]
import { render, screen, fireEvent } from '@testing-library/react';
import { describe, it, expect, vi, beforeEach } from 'vitest';
import React from 'react';
import { I18nextProvider } from 'react-i18next';
import i18n from '@/test/i18n-test';
import { TaskPanel } from '../TaskPanel';
import type { IncidentTask } from '../../types';

const mockTasks: IncidentTask[] = [
  {
    id: 't1',
    incident_id: 'inc-1',
    title: 'Check server logs',
    description: 'Review error logs from the past 24h',
    status: 'pending',
    assignee_name: 'Alice',
    created_at: '2026-03-01T10:00:00Z',
    updated_at: '2026-03-01T10:00:00Z',
  },
  {
    id: 't2',
    incident_id: 'inc-1',
    title: 'Restart service',
    status: 'in_progress',
    assignee_name: 'Bob',
    due_date: '2026-03-05',
    created_at: '2026-03-01T11:00:00Z',
    updated_at: '2026-03-01T11:00:00Z',
  },
  {
    id: 't3',
    incident_id: 'inc-1',
    title: 'Verify fix',
    status: 'completed',
    created_at: '2026-03-01T12:00:00Z',
    updated_at: '2026-03-01T12:00:00Z',
  },
];

function renderWithI18n(ui: React.ReactElement) {
  return render(<I18nextProvider i18n={i18n}>{ui}</I18nextProvider>);
}

describe('TaskPanel', () => {
  beforeEach(() => { vi.clearAllMocks(); });

  it('renders empty state when no tasks', () => {
    renderWithI18n(<TaskPanel tasks={[]} />);
    expect(screen.getByText('collaboration.no_tasks')).toBeInTheDocument();
  });

  it('renders loading skeletons when isLoading', () => {
    const { container } = renderWithI18n(<TaskPanel isLoading />);
    expect(container.querySelector('[aria-busy="true"]')).toBeInTheDocument();
  });

  it('renders task titles', () => {
    renderWithI18n(<TaskPanel tasks={mockTasks} />);
    expect(screen.getByText('Check server logs')).toBeInTheDocument();
    expect(screen.getByText('Restart service')).toBeInTheDocument();
    expect(screen.getByText('Verify fix')).toBeInTheDocument();
  });

  it('shows task count in header', () => {
    renderWithI18n(<TaskPanel tasks={mockTasks} />);
    expect(screen.getByText(/\(3\)/)).toBeInTheDocument();
  });

  it('shows status badges', () => {
    renderWithI18n(<TaskPanel tasks={mockTasks} />);
    expect(screen.getByText('collaboration.task_status_pending')).toBeInTheDocument();
    // in_progress appears both as a badge and as a transition button, so use getAllByText
    expect(screen.getAllByText('collaboration.task_status_in_progress').length).toBeGreaterThanOrEqual(1);
    // completed also appears as a transition button for in_progress tasks
    expect(screen.getAllByText('collaboration.task_status_completed').length).toBeGreaterThanOrEqual(1);
  });

  it('shows Add Task button when onAddTask provided', () => {
    const onAdd = vi.fn();
    renderWithI18n(<TaskPanel tasks={mockTasks} onAddTask={onAdd} />);
    const addButton = screen.getByRole('button', { name: /collaboration\.add_task/i });
    fireEvent.click(addButton);
    expect(onAdd).toHaveBeenCalled();
  });

  it('shows transition buttons for pending tasks', () => {
    const onStatusChange = vi.fn();
    renderWithI18n(<TaskPanel tasks={[mockTasks[0]!]} onStatusChange={onStatusChange} />);
    // Pending task should show "In Progress" and "Cancelled" transition buttons
    const buttons = screen.getAllByRole('button');
    const inProgressBtn = buttons.find((b) => b.textContent === 'collaboration.task_status_in_progress');
    expect(inProgressBtn).toBeDefined();
  });

  it('calls onDeleteTask when delete clicked', () => {
    const onDelete = vi.fn();
    renderWithI18n(<TaskPanel tasks={[mockTasks[0]!]} onDeleteTask={onDelete} />);
    const deleteBtn = screen.getByText('collaboration.delete');
    fireEvent.click(deleteBtn);
    expect(onDelete).toHaveBeenCalledWith('t1');
  });

  it('does not show transition buttons for completed tasks', () => {
    renderWithI18n(<TaskPanel tasks={[mockTasks[2]!]} />);
    // Completed tasks should have no status transition buttons
    const buttons = screen.queryAllByRole('button');
    const statusBtns = buttons.filter((b) =>
      b.textContent?.startsWith('collaboration.task_status_'),
    );
    expect(statusBtns).toHaveLength(0);
  });
});
