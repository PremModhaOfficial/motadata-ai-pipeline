// [traces-to: FE-INC-04.4]
import React, { forwardRef } from 'react';
import { useTranslation } from 'react-i18next';
import { cn } from '@/utils/cn';
import type { IncidentTask } from '../types';

export interface TaskFormProps extends React.HTMLAttributes<HTMLFormElement> {
  task?: IncidentTask;
  incidentId?: string;
  onSubmit?: (e: React.FormEvent<HTMLFormElement>) => void;
  isSubmitting?: boolean;
  mode?: 'create' | 'edit';
}

const TaskForm = forwardRef<HTMLFormElement, TaskFormProps>(
  ({ className, task: _task, incidentId: _incidentId, onSubmit, isSubmitting: _isSubmitting, mode: _mode, ...props }, ref) => {
    const { t } = useTranslation('incidents');

    return (
      <form ref={ref} className={cn('mdt-space-y-4', className)} onSubmit={onSubmit} aria-label={t('task_form_label', 'Task form')} noValidate {...props}>
        <p className="mdt-text-sm mdt-text-muted-foreground">{t('task_form_placeholder', 'Task form')}</p>
      </form>
    );
  },
);

TaskForm.displayName = 'TaskForm';

export { TaskForm };
