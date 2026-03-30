// [traces-to: FE-INC-01.2, FE-INC-01.3, FE-INC-04.1, FE-INC-04.2, FE-INC-04.3, FE-INC-04.4]
import React, { useState, useCallback } from 'react';
import { useParams, useNavigate } from 'react-router-dom';
import { useTranslation } from 'react-i18next';
import { useIncident, useTransitionStatus, incidentKeys } from '../services/incidents-api';
import { useConversations, useAddConversation, conversationKeys } from '../services/conversations-api';
import { useWorklogs, useAddWorklog, worklogKeys } from '../services/worklogs-api';
import { useTasks, useCreateTask, useUpdateTaskStatus, useDeleteTask, taskKeys } from '../services/tasks-api';
import type { IncidentStatus, ConversationEntryFormValues, WorklogEntryFormValues, TaskFormValues, TaskStatus } from '../types';
import { useQueryClient } from '@tanstack/react-query';
import { PageHeader } from '@/components/common/PageHeader';
import { StatusBadge } from '@/components/common/StatusBadge';
import { Skeleton } from '@/components/common/Skeleton';
import { ConversationThread } from '../components/ConversationThread';
import { ConversationEntryForm } from '../components/ConversationEntryForm';
import { WorklogPanel } from '../components/WorklogPanel';
import { WorklogEntryForm } from '../components/WorklogEntryForm';
import { WatcherPanel } from '../components/WatcherPanel';
import { TaskPanel } from '../components/TaskPanel';
import { TaskForm } from '../components/TaskForm';
import { cn } from '@/utils/cn';
import { formatDate } from '@/utils/format';

type TabId = 'details' | 'conversation' | 'worklog' | 'watchers' | 'tasks';

const STATUS_VARIANT_MAP: Record<IncidentStatus, 'error' | 'warning' | 'pending' | 'active' | 'inactive'> = {
  open: 'error', in_progress: 'warning', pending: 'pending', resolved: 'active', closed: 'inactive',
};

const PRIORITY_VARIANT_MAP = {
  critical: 'error' as const, high: 'warning' as const, medium: 'info' as const, low: 'inactive' as const,
};

const TRANSITIONS: Record<IncidentStatus, IncidentStatus[]> = {
  open: ['in_progress', 'pending', 'closed'],
  in_progress: ['pending', 'resolved', 'closed'],
  pending: ['in_progress', 'closed'],
  resolved: ['closed', 'open'],
  closed: ['open'],
};

const btnBase = cn(
  'mdt-rounded-md mdt-px-3 mdt-py-1.5 mdt-text-sm mdt-font-medium',
  'focus-visible:mdt-outline-2 disabled:mdt-opacity-50 disabled:mdt-cursor-not-allowed',
);

function DetailRow({ label, children }: { label: string; children: React.ReactNode }) {
  return (
    <div className="mdt-flex mdt-gap-4 mdt-py-2 mdt-border-b mdt-border-border last:mdt-border-0">
      <dt className="mdt-w-40 mdt-shrink-0 mdt-text-sm mdt-font-medium mdt-text-muted-foreground">{label}</dt>
      <dd className="mdt-text-sm mdt-text-foreground">{children}</dd>
    </div>
  );
}

function IncidentDetailPage(): React.JSX.Element {
  const { id } = useParams<{ id: string }>();
  const { t } = useTranslation('incidents');
  const navigate = useNavigate();
  const queryClient = useQueryClient();
  const [activeTab, setActiveTab] = useState<TabId>('details');
  const [showTaskForm, setShowTaskForm] = useState(false);

  const { data: incident, isLoading, isError, error } = useIncident(id ?? '');
  const transitionMutation = useTransitionStatus();

  // Collaboration data
  const conversations = useConversations(id ?? '');
  const addConversation = useAddConversation();
  const worklogs = useWorklogs(id ?? '');
  const addWorklog = useAddWorklog();
  const tasks = useTasks(id ?? '');
  const createTask = useCreateTask();
  const updateTaskStatus = useUpdateTaskStatus();
  const deleteTask = useDeleteTask();

  const handleTransition = useCallback((status: IncidentStatus) => {
    if (!id) return;
    transitionMutation.mutate(
      { id, status },
      { onSuccess: () => queryClient.invalidateQueries({ queryKey: incidentKeys.detail(id) }) },
    );
  }, [id, transitionMutation, queryClient]);

  const handleAddConversation = useCallback((values: ConversationEntryFormValues) => {
    if (!id) return;
    addConversation.mutate(
      { incidentId: id, data: values },
      { onSuccess: () => queryClient.invalidateQueries({ queryKey: conversationKeys.all(id) }) },
    );
  }, [id, addConversation, queryClient]);

  const handleAddWorklog = useCallback((values: WorklogEntryFormValues) => {
    if (!id) return;
    addWorklog.mutate(
      { incidentId: id, data: values },
      { onSuccess: () => queryClient.invalidateQueries({ queryKey: worklogKeys.all(id) }) },
    );
  }, [id, addWorklog, queryClient]);

  const handleCreateTask = useCallback((values: TaskFormValues) => {
    if (!id) return;
    createTask.mutate(
      { incidentId: id, data: values },
      {
        onSuccess: () => {
          queryClient.invalidateQueries({ queryKey: taskKeys.all(id) });
          setShowTaskForm(false);
        },
      },
    );
  }, [id, createTask, queryClient]);

  const handleTaskStatusChange = useCallback((taskId: string, status: TaskStatus) => {
    if (!id) return;
    updateTaskStatus.mutate(
      { incidentId: id, taskId, status },
      { onSuccess: () => queryClient.invalidateQueries({ queryKey: taskKeys.all(id) }) },
    );
  }, [id, updateTaskStatus, queryClient]);

  const handleDeleteTask = useCallback((taskId: string) => {
    if (!id) return;
    deleteTask.mutate(
      { incidentId: id, taskId },
      { onSuccess: () => queryClient.invalidateQueries({ queryKey: taskKeys.all(id) }) },
    );
  }, [id, deleteTask, queryClient]);

  if (isLoading) {
    return (
      <div className="mdt-p-6 mdt-space-y-4" aria-busy="true">
        <Skeleton className="mdt-h-8 mdt-w-64" />
        <Skeleton className="mdt-h-4 mdt-w-48" />
        <div className="mdt-space-y-3 mdt-mt-6">
          {Array.from({ length: 6 }).map((_, i) => (
            <Skeleton key={i} className="mdt-h-10 mdt-w-full" />
          ))}
        </div>
      </div>
    );
  }

  if (isError || !incident) {
    return (
      <div className="mdt-p-6">
        <p className="mdt-text-sm mdt-text-destructive" role="alert">
          {error?.message ?? t('errors.load_failed')}
        </p>
        <button type="button" onClick={() => navigate('/incidents')}
          className={cn(btnBase, 'mdt-mt-4 mdt-border mdt-border-input mdt-bg-background mdt-text-foreground hover:mdt-bg-muted')}
        >
          {t('detail.back')}
        </button>
      </div>
    );
  }

  const allowedTransitions = TRANSITIONS[incident.status] ?? [];

  const tabs: { id: TabId; label: string }[] = [
    { id: 'details', label: t('collaboration.tab_details') },
    { id: 'conversation', label: t('collaboration.tab_conversation') },
    { id: 'worklog', label: t('collaboration.tab_worklog') },
    { id: 'tasks', label: t('collaboration.tab_tasks') },
    { id: 'watchers', label: t('collaboration.tab_watchers') },
  ];

  return (
    <div className="mdt-p-6">
      <PageHeader
        title={incident.title}
        actions={
          <div className="mdt-flex mdt-gap-2">
            <button type="button" onClick={() => navigate(`/incidents/${id}/edit`)}
              className={cn(btnBase, 'mdt-border mdt-border-input mdt-bg-background mdt-text-foreground hover:mdt-bg-muted')}
            >
              {t('detail.edit')}
            </button>
            <button type="button" onClick={() => navigate('/incidents')}
              className={cn(btnBase, 'mdt-border mdt-border-input mdt-bg-background mdt-text-foreground hover:mdt-bg-muted')}
            >
              {t('detail.back')}
            </button>
          </div>
        }
      />

      {/* Tab navigation */}
      <div className="mdt-mb-6 mdt-border-b mdt-border-border" role="tablist" aria-label={t('collaboration.tabs_label')}>
        <div className="mdt-flex mdt-gap-0">
          {tabs.map((tab) => (
            <button
              key={tab.id}
              type="button"
              role="tab"
              aria-selected={activeTab === tab.id}
              aria-controls={`tabpanel-${tab.id}`}
              onClick={() => setActiveTab(tab.id)}
              className={cn(
                'mdt-px-4 mdt-py-2.5 mdt-text-sm mdt-font-medium mdt-border-b-2 mdt-transition-colors',
                'focus-visible:mdt-outline-2',
                activeTab === tab.id
                  ? 'mdt-border-primary mdt-text-primary'
                  : 'mdt-border-transparent mdt-text-muted-foreground hover:mdt-text-foreground hover:mdt-border-border',
              )}
            >
              {tab.label}
            </button>
          ))}
        </div>
      </div>

      {/* Tab panels */}
      <div className="mdt-max-w-3xl">
        {activeTab === 'details' && (
          <div id="tabpanel-details" role="tabpanel" aria-labelledby="tab-details">
            <dl>
              <DetailRow label={t('fields.status')}>
                <StatusBadge label={t(`status.${incident.status}`)} variant={STATUS_VARIANT_MAP[incident.status]} />
              </DetailRow>
              <DetailRow label={t('fields.priority')}>
                <StatusBadge label={t(`priority.${incident.priority}`)} variant={PRIORITY_VARIANT_MAP[incident.priority]} />
              </DetailRow>
              <DetailRow label={t('fields.assignee')}>
                {incident.assignee_name ?? t('list.unassigned')}
              </DetailRow>
              <DetailRow label={t('fields.reporter')}>
                {incident.reporter_name}
              </DetailRow>
              <DetailRow label={t('fields.description')}>
                <p className="mdt-whitespace-pre-wrap">{incident.description}</p>
              </DetailRow>
              <DetailRow label={t('fields.created_at')}>
                {formatDate(incident.created_at)}
              </DetailRow>
              <DetailRow label={t('fields.updated_at')}>
                {formatDate(incident.updated_at)}
              </DetailRow>
            </dl>

            {allowedTransitions.length > 0 && (
              <div className="mdt-mt-6">
                <h2 className="mdt-text-sm mdt-font-medium mdt-text-foreground mdt-mb-3">{t('detail.transition_label')}</h2>
                <div className="mdt-flex mdt-flex-wrap mdt-gap-2">
                  {allowedTransitions.map((status) => (
                    <button key={status} type="button"
                      disabled={transitionMutation.isPending}
                      onClick={() => handleTransition(status)}
                      className={cn(btnBase, 'mdt-bg-primary mdt-text-primary-foreground hover:mdt-bg-primary/90')}
                    >
                      {t(`status.${status}`)}
                    </button>
                  ))}
                </div>
                {transitionMutation.isError && (
                  <p className="mdt-mt-2 mdt-text-xs mdt-text-destructive" role="alert">
                    {transitionMutation.error?.message ?? t('errors.transition_failed')}
                  </p>
                )}
              </div>
            )}
          </div>
        )}

        {activeTab === 'conversation' && (
          <div id="tabpanel-conversation" role="tabpanel" aria-labelledby="tab-conversation" className="mdt-space-y-6">
            <ConversationThread
              entries={conversations.data}
              isLoading={conversations.isLoading}
            />
            <ConversationEntryForm
              incidentId={id}
              onSubmitEntry={handleAddConversation}
              isSubmitting={addConversation.isPending}
            />
          </div>
        )}

        {activeTab === 'worklog' && (
          <div id="tabpanel-worklog" role="tabpanel" aria-labelledby="tab-worklog" className="mdt-space-y-6">
            <WorklogPanel
              entries={worklogs.data}
              isLoading={worklogs.isLoading}
            />
            <WorklogEntryForm
              incidentId={id}
              onSubmitEntry={handleAddWorklog}
              isSubmitting={addWorklog.isPending}
            />
          </div>
        )}

        {activeTab === 'tasks' && (
          <div id="tabpanel-tasks" role="tabpanel" aria-labelledby="tab-tasks" className="mdt-space-y-6">
            <TaskPanel
              tasks={tasks.data}
              isLoading={tasks.isLoading}
              incidentId={id}
              onAddTask={() => setShowTaskForm(true)}
              onStatusChange={handleTaskStatusChange}
              onDeleteTask={handleDeleteTask}
            />
            {showTaskForm && (
              <TaskForm
                incidentId={id}
                onSubmitTask={handleCreateTask}
                isSubmitting={createTask.isPending}
                mode="create"
                onCancel={() => setShowTaskForm(false)}
              />
            )}
          </div>
        )}

        {activeTab === 'watchers' && (
          <div id="tabpanel-watchers" role="tabpanel" aria-labelledby="tab-watchers">
            <WatcherPanel />
          </div>
        )}
      </div>
    </div>
  );
}

IncidentDetailPage.displayName = 'IncidentDetailPage';
export default IncidentDetailPage;
