// [traces-to: FE-INC-04.4]
import React, { forwardRef } from 'react';
import { useTranslation } from 'react-i18next';
import { useForm } from 'react-hook-form';
import { zodResolver } from '@hookform/resolvers/zod';
import { taskFormSchema, type TaskFormValues, type IncidentTask } from '../types';
import { cn } from '@/utils/cn';

export interface TaskFormProps extends Omit<React.HTMLAttributes<HTMLFormElement>, 'onSubmit'> {
  task?: IncidentTask;
  incidentId?: string;
  onSubmitTask: (values: TaskFormValues) => void;
  isSubmitting?: boolean;
  mode?: 'create' | 'edit';
  onCancel?: () => void;
}

const inputClass = cn(
  'mdt-w-full mdt-rounded-md mdt-border mdt-border-input mdt-bg-background mdt-px-3 mdt-py-2',
  'mdt-text-sm mdt-text-foreground placeholder:mdt-text-muted-foreground',
  'focus:mdt-outline-none focus:mdt-ring-2 focus:mdt-ring-ring',
);

const labelClass = 'mdt-block mdt-text-sm mdt-font-medium mdt-text-foreground mdt-mb-1';
const errorClass = 'mdt-mt-1 mdt-text-xs mdt-text-destructive';

const TaskForm = forwardRef<HTMLFormElement, TaskFormProps>(
  ({ className, task, onSubmitTask, isSubmitting, mode = 'create', onCancel, ...props }, ref) => {
    const { t } = useTranslation('incidents');

    const {
      register,
      handleSubmit,
      reset,
      formState: { errors },
    } = useForm<TaskFormValues>({
      resolver: zodResolver(taskFormSchema),
      defaultValues: {
        title: task?.title ?? '',
        description: task?.description ?? '',
        assignee_id: task?.assignee_id ?? undefined,
        due_date: task?.due_date ?? undefined,
      },
    });

    const onSubmit = handleSubmit((values) => {
      onSubmitTask(values);
      if (mode === 'create') reset();
    });

    return (
      <form
        ref={ref}
        className={cn('mdt-space-y-4', className)}
        onSubmit={onSubmit}
        aria-label={t(mode === 'create' ? 'collaboration.create_task' : 'collaboration.edit_task')}
        noValidate
        {...props}
      >
        <div>
          <label htmlFor="task-title" className={labelClass}>
            {t('collaboration.task_title')}
          </label>
          <input
            id="task-title"
            type="text"
            {...register('title')}
            placeholder={t('collaboration.task_title_placeholder')}
            className={cn(inputClass, errors.title && 'mdt-border-destructive')}
            aria-invalid={Boolean(errors.title)}
            aria-describedby={errors.title ? 'task-title-error' : undefined}
          />
          {errors.title && (
            <p id="task-title-error" className={errorClass}>
              {t(errors.title.message ?? 'errors.task_title_required')}
            </p>
          )}
        </div>
        <div>
          <label htmlFor="task-desc" className={labelClass}>
            {t('collaboration.task_description')}
          </label>
          <textarea
            id="task-desc"
            {...register('description')}
            rows={3}
            placeholder={t('collaboration.task_desc_placeholder')}
            className={cn(inputClass, 'mdt-resize-y')}
          />
        </div>
        <div>
          <label htmlFor="task-due" className={labelClass}>
            {t('collaboration.due_date')}
          </label>
          <input
            id="task-due"
            type="date"
            {...register('due_date')}
            className={cn(inputClass, 'mdt-w-48')}
          />
        </div>
        <div className="mdt-flex mdt-gap-3">
          <button
            type="submit"
            disabled={isSubmitting}
            className={cn(
              'mdt-rounded-md mdt-bg-primary mdt-px-4 mdt-py-2',
              'mdt-text-sm mdt-font-medium mdt-text-primary-foreground',
              'hover:mdt-bg-primary/90 disabled:mdt-opacity-50 disabled:mdt-cursor-not-allowed',
              'focus-visible:mdt-outline-2',
            )}
          >
            {isSubmitting
              ? t('collaboration.saving')
              : mode === 'create'
                ? t('collaboration.create_task')
                : t('collaboration.save_task')}
          </button>
          {onCancel && (
            <button
              type="button"
              onClick={onCancel}
              className={cn(
                'mdt-rounded-md mdt-border mdt-border-input mdt-bg-background mdt-px-4 mdt-py-2',
                'mdt-text-sm mdt-font-medium mdt-text-foreground',
                'hover:mdt-bg-muted focus-visible:mdt-outline-2',
              )}
            >
              {t('collaboration.cancel')}
            </button>
          )}
        </div>
      </form>
    );
  },
);

TaskForm.displayName = 'TaskForm';

export { TaskForm };
