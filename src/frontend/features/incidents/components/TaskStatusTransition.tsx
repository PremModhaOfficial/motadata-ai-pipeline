// [traces-to: FE-INC-04.4]
import React, { forwardRef } from 'react';
import { useTranslation } from 'react-i18next';
import { cn } from '@/utils/cn';
import type { TaskStatus } from '../types';

export interface TaskStatusTransitionProps extends React.HTMLAttributes<HTMLDivElement> {
  currentStatus?: TaskStatus;
  onStatusChange?: (status: TaskStatus) => void;
  disabled?: boolean;
}

const STATUS_OPTIONS: TaskStatus[] = ['pending', 'in_progress', 'completed', 'cancelled'];

const TaskStatusTransition = forwardRef<HTMLDivElement, TaskStatusTransitionProps>(
  ({ className, currentStatus = 'pending', onStatusChange, disabled, ...props }, ref) => {
    const { t } = useTranslation('incidents');

    return (
      <div ref={ref} className={cn('mdt-inline-flex', className)} aria-label={t('collaboration.task_status_label')} {...props}>
        <select
          value={currentStatus}
          onChange={(e) => onStatusChange?.(e.target.value as TaskStatus)}
          disabled={disabled}
          aria-label={t('collaboration.change_task_status')}
          className={cn(
            'mdt-rounded-md mdt-border mdt-border-input mdt-bg-background mdt-px-3 mdt-py-1.5',
            'mdt-text-sm mdt-text-foreground',
            'focus:mdt-outline-none focus:mdt-ring-2 focus:mdt-ring-ring',
            'disabled:mdt-opacity-50 disabled:mdt-cursor-not-allowed',
          )}
        >
          {STATUS_OPTIONS.map((status) => (
            <option key={status} value={status}>
              {t(`collaboration.task_status_${status}`)}
            </option>
          ))}
        </select>
      </div>
    );
  },
);

TaskStatusTransition.displayName = 'TaskStatusTransition';

export { TaskStatusTransition };
