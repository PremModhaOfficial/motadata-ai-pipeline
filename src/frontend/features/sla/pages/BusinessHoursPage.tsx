// [traces-to: FE-INC-05.0]
import React, { useState } from 'react';
import { useTranslation } from 'react-i18next';
import { useForm, useFieldArray } from 'react-hook-form';
import { zodResolver } from '@hookform/resolvers/zod';
import { useQueryClient } from '@tanstack/react-query';
import {
  useBusinessHoursList, useCreateBusinessHours, useDeleteBusinessHours, businessHoursKeys,
} from '../services/business-hours-api';
import { businessHoursFormSchema, type BusinessHoursFormValues, type BusinessHours } from '../types';
import { Skeleton } from '@/components/common/Skeleton';
import { EmptyState } from '@/components/common/EmptyState';
import { ConfirmDialog } from '@/components/common/ConfirmDialog';
import { StatusBadge } from '@/components/common/StatusBadge';
import { cn } from '@/utils/cn';

const DAY_LABELS = ['sunday', 'monday', 'tuesday', 'wednesday', 'thursday', 'friday', 'saturday'];
const DEFAULT_DAYS = DAY_LABELS.map((_, i) => ({
  day: i, enabled: i >= 1 && i <= 5, start_time: '09:00', end_time: '17:00',
}));

function BusinessHoursPage(): React.JSX.Element {
  const { t } = useTranslation('sla');
  const queryClient = useQueryClient();
  const { data, isLoading } = useBusinessHoursList();
  const [showForm, setShowForm] = useState(false);
  const [deleteTarget, setDeleteTarget] = useState<BusinessHours | null>(null);

  const invalidate = () => queryClient.invalidateQueries({ queryKey: businessHoursKeys.lists() });
  const createBH = useCreateBusinessHours({ onSuccess: () => { invalidate(); setShowForm(false); reset(); } });
  const deleteBH = useDeleteBusinessHours({ onSuccess: () => { invalidate(); setDeleteTarget(null); } });

  const { register, handleSubmit, control, reset, formState: { errors } } = useForm<BusinessHoursFormValues>({
    resolver: zodResolver(businessHoursFormSchema),
    defaultValues: { name: '', timezone: 'Asia/Kolkata', working_days: DEFAULT_DAYS, holidays: [] },
  });

  const { fields: dayFields } = useFieldArray({ control, name: 'working_days' });

  const inputClass = cn(
    'mdt-rounded-md mdt-border mdt-border-input mdt-bg-background mdt-px-3 mdt-py-1.5',
    'mdt-text-sm focus:mdt-outline-none focus:mdt-ring-2 focus:mdt-ring-ring',
  );

  const items = data?.items ?? [];

  return (
    <div>
      <div className="mdt-mb-4 mdt-flex mdt-items-center mdt-justify-between">
        <h2 className="mdt-text-lg mdt-font-semibold mdt-text-foreground">{t('business_hours.title')}</h2>
        <button type="button" onClick={() => setShowForm((v) => !v)}
          className="mdt-rounded-md mdt-bg-primary mdt-px-3 mdt-py-1.5 mdt-text-sm mdt-font-medium mdt-text-primary-foreground hover:mdt-bg-primary/90"
        >{showForm ? t('actions.cancel') : t('business_hours.add')}</button>
      </div>
      {showForm && (
        <form onSubmit={handleSubmit((d) => createBH.mutate(d))} className="mdt-mb-6 mdt-space-y-4 mdt-rounded-md mdt-border mdt-border-border mdt-p-4">
          <div className="mdt-grid mdt-grid-cols-2 mdt-gap-4">
            <div>
              <label htmlFor="bh-name" className="mdt-block mdt-text-sm mdt-font-medium mdt-text-foreground">{t('fields.name')}</label>
              <input id="bh-name" {...register('name')} className={cn(inputClass, 'mdt-mt-1 mdt-w-full', errors.name && 'mdt-border-destructive')} />
              {errors.name && <p className="mdt-mt-1 mdt-text-xs mdt-text-destructive">{t(errors.name.message ?? '')}</p>}
            </div>
            <div>
              <label htmlFor="bh-tz" className="mdt-block mdt-text-sm mdt-font-medium mdt-text-foreground">{t('fields.timezone')}</label>
              <input id="bh-tz" {...register('timezone')} className={cn(inputClass, 'mdt-mt-1 mdt-w-full')} />
            </div>
          </div>
          <fieldset>
            <legend className="mdt-text-sm mdt-font-medium mdt-text-foreground mdt-mb-2">{t('business_hours.schedule')}</legend>
            <div className="mdt-space-y-2">
              {dayFields.map((field, idx) => (
                <div key={field.id} className="mdt-flex mdt-items-center mdt-gap-3">
                  <label className="mdt-flex mdt-items-center mdt-gap-2 mdt-w-32 mdt-text-sm">
                    <input type="checkbox" {...register(`working_days.${idx}.enabled`)} className="mdt-rounded mdt-border-input" />
                    <span className="mdt-text-foreground mdt-capitalize">{t(`days.${DAY_LABELS[idx]}`)}</span>
                  </label>
                  <input type="hidden" {...register(`working_days.${idx}.day`, { valueAsNumber: true })} value={idx} />
                  <input type="time" {...register(`working_days.${idx}.start_time`)} className={inputClass} aria-label={t('fields.start_time')} />
                  <span className="mdt-text-sm mdt-text-muted-foreground">{t('business_hours.to')}</span>
                  <input type="time" {...register(`working_days.${idx}.end_time`)} className={inputClass} aria-label={t('fields.end_time')} />
                </div>
              ))}
            </div>
          </fieldset>
          <button type="submit" disabled={createBH.isPending}
            className="mdt-rounded-md mdt-bg-primary mdt-px-4 mdt-py-2 mdt-text-sm mdt-font-medium mdt-text-primary-foreground hover:mdt-bg-primary/90 disabled:mdt-opacity-50"
          >{createBH.isPending ? t('status.saving') : t('actions.save')}</button>
        </form>
      )}
      {isLoading ? (
        <div className="mdt-space-y-3" aria-busy="true">
          {Array.from({ length: 3 }).map((_, i) => <Skeleton key={i} className="mdt-h-16 mdt-w-full" />)}
        </div>
      ) : items.length === 0 ? (
        <EmptyState title={t('business_hours.empty_title')} description={t('business_hours.empty_description')} />
      ) : (
        <div className="mdt-space-y-3">
          {items.map((bh) => (
            <div key={bh.id} className="mdt-flex mdt-items-center mdt-justify-between mdt-rounded-md mdt-border mdt-border-border mdt-p-4">
              <div>
                <span className="mdt-text-sm mdt-font-medium mdt-text-foreground">{bh.name}</span>
                <span className="mdt-ml-2 mdt-text-xs mdt-text-muted-foreground">({bh.timezone})</span>
                {bh.is_default && <StatusBadge label={t('badge.default')} variant="info" className="mdt-ml-2" />}
              </div>
              <button type="button" onClick={() => setDeleteTarget(bh)} className="mdt-text-sm mdt-text-destructive hover:mdt-underline">{t('actions.delete')}</button>
            </div>
          ))}
        </div>
      )}
      <ConfirmDialog open={deleteTarget !== null} title={t('delete_dialog.title')}
        description={t('delete_dialog.description', { name: deleteTarget?.name })}
        onConfirm={() => { if (deleteTarget) deleteBH.mutate(deleteTarget.id); }}
        onCancel={() => setDeleteTarget(null)} isLoading={deleteBH.isPending} destructive
      />
    </div>
  );
}

BusinessHoursPage.displayName = 'BusinessHoursPage';
export default BusinessHoursPage;
