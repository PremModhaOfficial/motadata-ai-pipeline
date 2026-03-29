// [traces-to: FE-INC-01.3]
import React, { useEffect } from 'react';
import { useParams, useNavigate } from 'react-router-dom';
import { useTranslation } from 'react-i18next';
import { useForm } from 'react-hook-form';
import { zodResolver } from '@hookform/resolvers/zod';
import { useIncident, useUpdateIncident, incidentKeys } from '../services/incidents-api';
import { incidentEditSchema, type IncidentEditFormValues } from '../types';
import { useQueryClient } from '@tanstack/react-query';
import { PageHeader } from '@/components/common/PageHeader';
import { Skeleton } from '@/components/common/Skeleton';
import { cn } from '@/utils/cn';

const PRIORITY_OPTIONS = ['critical', 'high', 'medium', 'low'] as const;

const inputClass = cn(
  'mdt-w-full mdt-rounded-md mdt-border mdt-border-input mdt-bg-background mdt-px-3 mdt-py-2',
  'mdt-text-sm mdt-text-foreground placeholder:mdt-text-muted-foreground',
  'focus:mdt-outline-none focus:mdt-ring-2 focus:mdt-ring-ring',
);

const labelClass = 'mdt-block mdt-text-sm mdt-font-medium mdt-text-foreground mdt-mb-1';
const errorClass = 'mdt-mt-1 mdt-text-xs mdt-text-destructive';

function IncidentEditPage(): React.JSX.Element {
  const { id } = useParams<{ id: string }>();
  const { t } = useTranslation('incidents');
  const navigate = useNavigate();
  const queryClient = useQueryClient();
  const { data: incident, isLoading, isError, error } = useIncident(id ?? '');
  const updateMutation = useUpdateIncident();

  const {
    register,
    handleSubmit,
    reset,
    formState: { errors, isSubmitting, isDirty },
  } = useForm<IncidentEditFormValues>({
    resolver: zodResolver(incidentEditSchema),
    defaultValues: { title: '', description: '', priority: 'medium' },
  });

  useEffect(() => {
    if (incident) {
      reset({
        title: incident.title,
        description: incident.description,
        priority: incident.priority,
        category_id: incident.category_id,
      });
    }
  }, [incident, reset]);

  const onSubmit = handleSubmit((values) => {
    if (!id) return;
    updateMutation.mutate(
      { id, data: values },
      {
        onSuccess: () => {
          queryClient.invalidateQueries({ queryKey: incidentKeys.detail(id) });
          navigate(`/incidents/${id}`);
        },
      },
    );
  });

  if (isLoading) {
    return (
      <div className="mdt-p-6 mdt-space-y-4" aria-busy="true">
        <Skeleton className="mdt-h-8 mdt-w-48" />
        <div className="mdt-space-y-3 mdt-mt-4 mdt-max-w-2xl">
          {Array.from({ length: 3 }).map((_, i) => (
            <Skeleton key={i} className="mdt-h-12 mdt-w-full" />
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
          className={cn(
            'mdt-mt-4 mdt-rounded-md mdt-border mdt-border-input mdt-bg-background mdt-px-4 mdt-py-2',
            'mdt-text-sm mdt-font-medium mdt-text-foreground hover:mdt-bg-muted focus-visible:mdt-outline-2',
          )}
        >
          {t('detail.back')}
        </button>
      </div>
    );
  }

  return (
    <div className="mdt-p-6">
      <PageHeader title={t('edit.title')} description={t('edit.description')} />
      <form onSubmit={onSubmit} className="mdt-max-w-2xl mdt-space-y-5" noValidate>
        <div>
          <label htmlFor="edit-title" className={labelClass}>{t('fields.title')}</label>
          <input
            id="edit-title"
            type="text"
            {...register('title')}
            className={cn(inputClass, errors.title && 'mdt-border-destructive')}
            aria-invalid={Boolean(errors.title)}
            aria-describedby={errors.title ? 'edit-title-error' : undefined}
          />
          {errors.title && <p id="edit-title-error" className={errorClass}>{t(errors.title.message ?? 'errors.title_required')}</p>}
        </div>

        <div>
          <label htmlFor="edit-description" className={labelClass}>{t('fields.description')}</label>
          <textarea
            id="edit-description"
            rows={5}
            {...register('description')}
            className={cn(inputClass, 'mdt-resize-y', errors.description && 'mdt-border-destructive')}
            aria-invalid={Boolean(errors.description)}
            aria-describedby={errors.description ? 'edit-desc-error' : undefined}
          />
          {errors.description && <p id="edit-desc-error" className={errorClass}>{t(errors.description.message ?? 'errors.description_required')}</p>}
        </div>

        <div>
          <label htmlFor="edit-priority" className={labelClass}>{t('fields.priority')}</label>
          <select
            id="edit-priority"
            {...register('priority')}
            className={cn(inputClass, errors.priority && 'mdt-border-destructive')}
            aria-invalid={Boolean(errors.priority)}
          >
            {PRIORITY_OPTIONS.map((p) => (
              <option key={p} value={p}>{t(`priority.${p}`)}</option>
            ))}
          </select>
        </div>

        {updateMutation.isError && (
          <p className="mdt-text-sm mdt-text-destructive" role="alert">
            {updateMutation.error?.message ?? t('errors.update_failed')}
          </p>
        )}

        <div className="mdt-flex mdt-gap-3 mdt-pt-2">
          <button
            type="submit"
            disabled={isSubmitting || updateMutation.isPending || !isDirty}
            className={cn(
              'mdt-rounded-md mdt-bg-primary mdt-px-4 mdt-py-2',
              'mdt-text-sm mdt-font-medium mdt-text-primary-foreground',
              'hover:mdt-bg-primary/90 disabled:mdt-opacity-50 disabled:mdt-cursor-not-allowed',
              'focus-visible:mdt-outline-2',
            )}
          >
            {updateMutation.isPending ? t('edit.saving') : t('edit.save')}
          </button>
          <button
            type="button"
            onClick={() => navigate(`/incidents/${id}`)}
            className={cn(
              'mdt-rounded-md mdt-border mdt-border-input mdt-bg-background mdt-px-4 mdt-py-2',
              'mdt-text-sm mdt-font-medium mdt-text-foreground',
              'hover:mdt-bg-muted focus-visible:mdt-outline-2',
            )}
          >
            {t('edit.cancel')}
          </button>
        </div>
      </form>
    </div>
  );
}

IncidentEditPage.displayName = 'IncidentEditPage';
export default IncidentEditPage;
