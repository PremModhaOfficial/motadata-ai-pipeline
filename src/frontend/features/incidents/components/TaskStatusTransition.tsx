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

const TaskStatusTransition = forwardRef<HTMLDivElement, TaskStatusTransitionProps>(
  ({ className, currentStatus: _currentStatus, onStatusChange: _onStatusChange, disabled: _disabled, ...props }, ref) => {
    const { t } = useTranslation('incidents');

    return (
      <div ref={ref} className={cn('mdt-inline-flex', className)} aria-label={t('task_status_label', 'Task status')} {...props}>
        <div className="mdt-h-8 mdt-rounded-md mdt-border mdt-border-input mdt-bg-background mdt-px-3" />
      </div>
    );
  },
);

TaskStatusTransition.displayName = 'TaskStatusTransition';

export { TaskStatusTransition };
