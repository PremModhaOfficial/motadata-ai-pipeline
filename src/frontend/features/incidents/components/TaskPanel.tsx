// [traces-to: FE-INC-04.4]
import React, { forwardRef } from 'react';
import { useTranslation } from 'react-i18next';
import { cn } from '@/utils/cn';
import { Skeleton } from '@/components/common/Skeleton';
import { StatusBadge } from '@/components/common/StatusBadge';
import { EmptyState } from '@/components/common/EmptyState';
import { formatDate } from '@/utils/format';
import type { IncidentTask, TaskStatus } from '../types';

const TASK_STATUS_VARIANT: Record<TaskStatus, 'pending' | 'warning' | 'active' | 'inactive'> = {
  pending: 'pending',
  in_progress: 'warning',
  completed: 'active',
  cancelled: 'inactive',
};

export interface TaskPanelProps extends React.HTMLAttributes<HTMLDivElement> {
  tasks?: IncidentTask[];
  incidentId?: string;
  isLoading?: boolean;
  onAddTask?: () => void;
  onStatusChange?: (taskId: string, status: TaskStatus) => void;
  onDeleteTask?: (taskId: string) => void;
}

const TASK_TRANSITIONS: Record<TaskStatus, TaskStatus[]> = {
  pending: ['in_progress', 'cancelled'],
  in_progress: ['completed', 'cancelled'],
  completed: [],
  cancelled: [],
};

const TaskPanel = forwardRef<HTMLDivElement, TaskPanelProps>(
  ({ className, tasks, isLoading, onAddTask, onStatusChange, onDeleteTask, ...props }, ref) => {
    const { t } = useTranslation('incidents');

    if (isLoading) {
      return (
        <div ref={ref} className={cn('mdt-space-y-3', className)} aria-busy="true" {...props}>
          {Array.from({ length: 3 }).map((_, i) => (
            <Skeleton key={i} className="mdt-h-16 mdt-w-full mdt-rounded-md" />
          ))}
        </div>
      );
    }

    const items = tasks ?? [];

    return (
      <div ref={ref} className={cn('mdt-space-y-4', className)} aria-label={t('collaboration.tasks')} {...props}>
        <div className="mdt-flex mdt-items-center mdt-justify-between">
          <h3 className="mdt-text-sm mdt-font-medium mdt-text-foreground">
            {t('collaboration.tasks')} ({items.length})
          </h3>
          {onAddTask && (
            <button
              type="button"
              onClick={onAddTask}
              className={cn(
                'mdt-rounded-md mdt-bg-primary mdt-px-3 mdt-py-1.5',
                'mdt-text-sm mdt-font-medium mdt-text-primary-foreground',
                'hover:mdt-bg-primary/90 focus-visible:mdt-outline-2',
              )}
            >
              {t('collaboration.add_task')}
            </button>
          )}
        </div>

        {items.length === 0 ? (
          <EmptyState
            title={t('collaboration.no_tasks')}
            description={t('collaboration.no_tasks_desc')}
          />
        ) : (
          <div className="mdt-space-y-3">
            {items.map((task) => {
              const transitions = TASK_TRANSITIONS[task.status] ?? [];
              return (
                <div
                  key={task.id}
                  className="mdt-rounded-md mdt-border mdt-border-border mdt-p-3"
                >
                  <div className="mdt-flex mdt-items-start mdt-justify-between mdt-gap-2">
                    <div className="mdt-flex-1">
                      <p className="mdt-text-sm mdt-font-medium mdt-text-foreground">
                        {task.title}
                      </p>
                      {task.description && (
                        <p className="mdt-mt-1 mdt-text-xs mdt-text-muted-foreground">
                          {task.description}
                        </p>
                      )}
                    </div>
                    <StatusBadge
                      label={t(`collaboration.task_status_${task.status}`)}
                      variant={TASK_STATUS_VARIANT[task.status]}
                    />
                  </div>
                  <div className="mdt-mt-2 mdt-flex mdt-items-center mdt-gap-2 mdt-text-xs mdt-text-muted-foreground">
                    {task.assignee_name && (
                      <span>{t('collaboration.assigned_to')}: {task.assignee_name}</span>
                    )}
                    {task.due_date && (
                      <span>{t('collaboration.due')}: {formatDate(task.due_date, { format: 'date' })}</span>
                    )}
                  </div>
                  {(transitions.length > 0 || onDeleteTask) && (
                    <div className="mdt-mt-2 mdt-flex mdt-flex-wrap mdt-gap-2">
                      {transitions.map((status) => (
                        <button
                          key={status}
                          type="button"
                          onClick={() => onStatusChange?.(task.id, status)}
                          className={cn(
                            'mdt-rounded-md mdt-border mdt-border-input mdt-bg-background mdt-px-2 mdt-py-1',
                            'mdt-text-xs mdt-font-medium mdt-text-foreground',
                            'hover:mdt-bg-muted focus-visible:mdt-outline-2',
                          )}
                        >
                          {t(`collaboration.task_status_${status}`)}
                        </button>
                      ))}
                      {onDeleteTask && (
                        <button
                          type="button"
                          onClick={() => onDeleteTask(task.id)}
                          aria-label={t('collaboration.delete_task_label', { title: task.title })}
                          className={cn(
                            'mdt-rounded-md mdt-px-2 mdt-py-1 mdt-text-xs mdt-text-destructive',
                            'hover:mdt-bg-destructive/10 focus-visible:mdt-outline-2',
                          )}
                        >
                          {t('collaboration.delete')}
                        </button>
                      )}
                    </div>
                  )}
                </div>
              );
            })}
          </div>
        )}
      </div>
    );
  },
);

TaskPanel.displayName = 'TaskPanel';

export { TaskPanel };
