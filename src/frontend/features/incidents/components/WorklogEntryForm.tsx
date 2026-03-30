// [traces-to: FE-INC-04.2]
import React, { forwardRef } from 'react';
import { useTranslation } from 'react-i18next';
import { useForm } from 'react-hook-form';
import { zodResolver } from '@hookform/resolvers/zod';
import { worklogEntrySchema, type WorklogEntryFormValues } from '../types';
import { cn } from '@/utils/cn';

export interface WorklogEntryFormProps extends Omit<React.HTMLAttributes<HTMLFormElement>, 'onSubmit'> {
  incidentId?: string;
  onSubmitEntry: (values: WorklogEntryFormValues) => void;
  isSubmitting?: boolean;
}

const inputClass = cn(
  'mdt-w-full mdt-rounded-md mdt-border mdt-border-input mdt-bg-background mdt-px-3 mdt-py-2',
  'mdt-text-sm mdt-text-foreground placeholder:mdt-text-muted-foreground',
  'focus:mdt-outline-none focus:mdt-ring-2 focus:mdt-ring-ring',
);

const labelClass = 'mdt-block mdt-text-sm mdt-font-medium mdt-text-foreground mdt-mb-1';
const errorClass = 'mdt-mt-1 mdt-text-xs mdt-text-destructive';

const WorklogEntryForm = forwardRef<HTMLFormElement, WorklogEntryFormProps>(
  ({ className, onSubmitEntry, isSubmitting, ...props }, ref) => {
    const { t } = useTranslation('incidents');

    const {
      register,
      handleSubmit,
      reset,
      formState: { errors },
    } = useForm<WorklogEntryFormValues>({
      resolver: zodResolver(worklogEntrySchema),
      defaultValues: { description: '', time_spent_minutes: 30 },
    });

    const onSubmit = handleSubmit((values) => {
      onSubmitEntry(values);
      reset();
    });

    return (
      <form
        ref={ref}
        className={cn('mdt-space-y-3', className)}
        onSubmit={onSubmit}
        aria-label={t('collaboration.add_worklog')}
        noValidate
        {...props}
      >
        <div>
          <label htmlFor="worklog-desc" className={labelClass}>
            {t('collaboration.work_description')}
          </label>
          <textarea
            id="worklog-desc"
            {...register('description')}
            rows={3}
            placeholder={t('collaboration.worklog_desc_placeholder')}
            className={cn(inputClass, 'mdt-resize-y', errors.description && 'mdt-border-destructive')}
            aria-invalid={Boolean(errors.description)}
            aria-describedby={errors.description ? 'wl-desc-error' : undefined}
          />
          {errors.description && (
            <p id="wl-desc-error" className={errorClass}>
              {t(errors.description.message ?? 'errors.worklog_description_required')}
            </p>
          )}
        </div>
        <div>
          <label htmlFor="worklog-time" className={labelClass}>
            {t('collaboration.time_spent_minutes')}
          </label>
          <input
            id="worklog-time"
            type="number"
            min={1}
            {...register('time_spent_minutes', { valueAsNumber: true })}
            className={cn(inputClass, 'mdt-w-32', errors.time_spent_minutes && 'mdt-border-destructive')}
            aria-invalid={Boolean(errors.time_spent_minutes)}
            aria-describedby={errors.time_spent_minutes ? 'wl-time-error' : undefined}
          />
          {errors.time_spent_minutes && (
            <p id="wl-time-error" className={errorClass}>
              {t(errors.time_spent_minutes.message ?? 'errors.time_positive')}
            </p>
          )}
        </div>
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
          {isSubmitting ? t('collaboration.saving') : t('collaboration.add_worklog')}
        </button>
      </form>
    );
  },
);

WorklogEntryForm.displayName = 'WorklogEntryForm';

export { WorklogEntryForm };
