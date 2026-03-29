// [traces-to: FE-INC-01.1]
import React from 'react';
import { useNavigate } from 'react-router-dom';
import { useTranslation } from 'react-i18next';
import { useForm } from 'react-hook-form';
import { zodResolver } from '@hookform/resolvers/zod';
import { useCreateIncident } from '../services/incidents-api';
import { incidentCreateSchema, type IncidentCreateFormValues } from '../types';
import { PageHeader } from '@/components/common/PageHeader';
import { cn } from '@/utils/cn';

const PRIORITY_OPTIONS = ['critical', 'high', 'medium', 'low'] as const;

const inputClass = cn(
  'mdt-w-full mdt-rounded-md mdt-border mdt-border-input mdt-bg-background mdt-px-3 mdt-py-2',
  'mdt-text-sm mdt-text-foreground placeholder:mdt-text-muted-foreground',
  'focus:mdt-outline-none focus:mdt-ring-2 focus:mdt-ring-ring',
);

const labelClass = 'mdt-block mdt-text-sm mdt-font-medium mdt-text-foreground mdt-mb-1';
const errorClass = 'mdt-mt-1 mdt-text-xs mdt-text-destructive';

function IncidentCreatePage(): React.JSX.Element {
  const { t } = useTranslation('incidents');
  const navigate = useNavigate();
  const createMutation = useCreateIncident();

  const {
    register,
    handleSubmit,
    formState: { errors, isSubmitting },
  } = useForm<IncidentCreateFormValues>({
    resolver: zodResolver(incidentCreateSchema),
    defaultValues: { title: '', description: '', priority: 'medium' },
  });

  const onSubmit = handleSubmit((values) => {
    createMutation.mutate(values, {
      onSuccess: () => navigate('/incidents'),
    });
  });

  return (
    <div className="mdt-p-6">
      <PageHeader title={t('create.title')} description={t('create.description')} />
      <form onSubmit={onSubmit} className="mdt-max-w-2xl mdt-space-y-5" noValidate>
        <div>
          <label htmlFor="title" className={labelClass}>{t('fields.title')}</label>
          <input
            id="title"
            type="text"
            {...register('title')}
            placeholder={t('create.title_placeholder')}
            className={cn(inputClass, errors.title && 'mdt-border-destructive')}
            aria-invalid={Boolean(errors.title)}
            aria-describedby={errors.title ? 'title-error' : undefined}
          />
          {errors.title && <p id="title-error" className={errorClass}>{t(errors.title.message ?? 'errors.title_required')}</p>}
        </div>

        <div>
          <label htmlFor="description" className={labelClass}>{t('fields.description')}</label>
          <textarea
            id="description"
            rows={5}
            {...register('description')}
            placeholder={t('create.description_placeholder')}
            className={cn(inputClass, 'mdt-resize-y', errors.description && 'mdt-border-destructive')}
            aria-invalid={Boolean(errors.description)}
            aria-describedby={errors.description ? 'desc-error' : undefined}
          />
          {errors.description && <p id="desc-error" className={errorClass}>{t(errors.description.message ?? 'errors.description_required')}</p>}
        </div>

        <div>
          <label htmlFor="priority" className={labelClass}>{t('fields.priority')}</label>
          <select
            id="priority"
            {...register('priority')}
            className={cn(inputClass, errors.priority && 'mdt-border-destructive')}
            aria-invalid={Boolean(errors.priority)}
          >
            {PRIORITY_OPTIONS.map((p) => (
              <option key={p} value={p}>{t(`priority.${p}`)}</option>
            ))}
          </select>
          {errors.priority && <p className={errorClass}>{t('errors.priority_required')}</p>}
        </div>

        {createMutation.isError && (
          <p className="mdt-text-sm mdt-text-destructive" role="alert">
            {createMutation.error?.message ?? t('errors.create_failed')}
          </p>
        )}

        <div className="mdt-flex mdt-gap-3 mdt-pt-2">
          <button
            type="submit"
            disabled={isSubmitting || createMutation.isPending}
            className={cn(
              'mdt-rounded-md mdt-bg-primary mdt-px-4 mdt-py-2',
              'mdt-text-sm mdt-font-medium mdt-text-primary-foreground',
              'hover:mdt-bg-primary/90 disabled:mdt-opacity-50 disabled:mdt-cursor-not-allowed',
              'focus-visible:mdt-outline-2',
            )}
          >
            {createMutation.isPending ? t('create.submitting') : t('create.submit')}
          </button>
          <button
            type="button"
            onClick={() => navigate('/incidents')}
            className={cn(
              'mdt-rounded-md mdt-border mdt-border-input mdt-bg-background mdt-px-4 mdt-py-2',
              'mdt-text-sm mdt-font-medium mdt-text-foreground',
              'hover:mdt-bg-muted focus-visible:mdt-outline-2',
            )}
          >
            {t('create.cancel')}
          </button>
        </div>
      </form>
    </div>
  );
}

IncidentCreatePage.displayName = 'IncidentCreatePage';
export default IncidentCreatePage;
