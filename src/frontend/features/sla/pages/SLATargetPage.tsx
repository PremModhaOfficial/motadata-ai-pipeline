// [traces-to: FE-INC-05.1]
import React, { useState } from 'react';
import { useTranslation } from 'react-i18next';
import { useForm } from 'react-hook-form';
import { zodResolver } from '@hookform/resolvers/zod';
import { useQueryClient } from '@tanstack/react-query';
import {
  useSLATargets, useCreateSLATarget, useUpdateSLATarget, useDeleteSLATarget, slaKeys,
} from '../services/sla-api';
import { slaTargetFormSchema, type SLATargetFormValues, type SLATarget } from '../types';
import { Skeleton } from '@/components/common/Skeleton';
import { EmptyState } from '@/components/common/EmptyState';
import { ConfirmDialog } from '@/components/common/ConfirmDialog';
import { StatusBadge } from '@/components/common/StatusBadge';
import { cn } from '@/utils/cn';

const PRIORITIES = ['critical', 'high', 'medium', 'low'];
const MODES = ['business_hours', 'calendar_hours'] as const;

function SLATargetPage(): React.JSX.Element {
  const { t } = useTranslation('sla');
  const queryClient = useQueryClient();
  const { data, isLoading } = useSLATargets();
  const [editTarget, setEditTarget] = useState<SLATarget | null>(null);
  const [showForm, setShowForm] = useState(false);
  const [deleteTarget, setDeleteTarget] = useState<SLATarget | null>(null);

  const invalidate = () => queryClient.invalidateQueries({ queryKey: slaKeys.targets() });
  const createTarget = useCreateSLATarget({ onSuccess: () => { invalidate(); resetForm(); } });
  const updateTarget = useUpdateSLATarget({ onSuccess: () => { invalidate(); resetForm(); } });
  const deleteTargetMut = useDeleteSLATarget({ onSuccess: () => { invalidate(); setDeleteTarget(null); } });

  const { register, handleSubmit, reset, formState: { errors } } = useForm<SLATargetFormValues>({
    resolver: zodResolver(slaTargetFormSchema),
    defaultValues: { priority: 'medium', response_target_minutes: 60, resolution_target_minutes: 480, mode: 'business_hours' },
  });

  const resetForm = () => { setShowForm(false); setEditTarget(null); reset({ priority: 'medium', response_target_minutes: 60, resolution_target_minutes: 480, mode: 'business_hours' }); };
  const handleEdit = (tgt: SLATarget) => {
    setEditTarget(tgt); setShowForm(true);
    reset({ priority: tgt.priority, response_target_minutes: tgt.response_target_minutes, resolution_target_minutes: tgt.resolution_target_minutes, mode: tgt.mode });
  };

  const onSubmit = (data: SLATargetFormValues) => {
    if (editTarget) { updateTarget.mutate({ id: editTarget.id, data }); } else { createTarget.mutate(data); }
  };

  const inputClass = cn(
    'mdt-mt-1 mdt-w-full mdt-rounded-md mdt-border mdt-border-input mdt-bg-background mdt-px-3 mdt-py-2',
    'mdt-text-sm focus:mdt-outline-none focus:mdt-ring-2 focus:mdt-ring-ring',
  );
  const items = data?.items ?? [];

  const PRIORITY_VARIANT = { critical: 'error' as const, high: 'warning' as const, medium: 'info' as const, low: 'inactive' as const };

  return (
    <div>
      <div className="mdt-mb-4 mdt-flex mdt-items-center mdt-justify-between">
        <h2 className="mdt-text-lg mdt-font-semibold mdt-text-foreground">{t('targets.title')}</h2>
        <button type="button" onClick={() => { resetForm(); setShowForm(true); }}
          className="mdt-rounded-md mdt-bg-primary mdt-px-3 mdt-py-1.5 mdt-text-sm mdt-font-medium mdt-text-primary-foreground hover:mdt-bg-primary/90"
        >{t('targets.add')}</button>
      </div>
      {showForm && (
        <form onSubmit={handleSubmit(onSubmit)} className="mdt-mb-6 mdt-space-y-4 mdt-rounded-md mdt-border mdt-border-border mdt-p-4 mdt-max-w-lg">
          <div>
            <label htmlFor="sla-pri" className="mdt-block mdt-text-sm mdt-font-medium mdt-text-foreground">{t('fields.priority')}</label>
            <select id="sla-pri" {...register('priority')} className={inputClass}>
              {PRIORITIES.map((p) => <option key={p} value={p}>{t(`priority.${p}`)}</option>)}
            </select>
          </div>
          <div className="mdt-grid mdt-grid-cols-2 mdt-gap-4">
            <div>
              <label htmlFor="sla-resp" className="mdt-block mdt-text-sm mdt-font-medium mdt-text-foreground">{t('fields.response_target')}</label>
              <input id="sla-resp" type="number" {...register('response_target_minutes', { valueAsNumber: true })}
                className={cn(inputClass, errors.response_target_minutes && 'mdt-border-destructive')} />
              <p className="mdt-mt-0.5 mdt-text-xs mdt-text-muted-foreground">{t('fields.minutes')}</p>
            </div>
            <div>
              <label htmlFor="sla-res" className="mdt-block mdt-text-sm mdt-font-medium mdt-text-foreground">{t('fields.resolution_target')}</label>
              <input id="sla-res" type="number" {...register('resolution_target_minutes', { valueAsNumber: true })}
                className={cn(inputClass, errors.resolution_target_minutes && 'mdt-border-destructive')} />
              <p className="mdt-mt-0.5 mdt-text-xs mdt-text-muted-foreground">{t('fields.minutes')}</p>
            </div>
          </div>
          <div>
            <label htmlFor="sla-mode" className="mdt-block mdt-text-sm mdt-font-medium mdt-text-foreground">{t('fields.mode')}</label>
            <select id="sla-mode" {...register('mode')} className={inputClass}>
              {MODES.map((m) => <option key={m} value={m}>{t(`mode.${m}`)}</option>)}
            </select>
          </div>
          <div className="mdt-flex mdt-gap-2">
            <button type="submit" disabled={createTarget.isPending || updateTarget.isPending}
              className="mdt-rounded-md mdt-bg-primary mdt-px-4 mdt-py-2 mdt-text-sm mdt-font-medium mdt-text-primary-foreground hover:mdt-bg-primary/90 disabled:mdt-opacity-50"
            >{editTarget ? t('actions.save') : t('actions.create')}</button>
            <button type="button" onClick={resetForm}
              className="mdt-rounded-md mdt-border mdt-border-border mdt-px-4 mdt-py-2 mdt-text-sm mdt-font-medium mdt-text-foreground hover:mdt-bg-accent"
            >{t('actions.cancel')}</button>
          </div>
        </form>
      )}
      {isLoading ? (
        <div className="mdt-space-y-3" aria-busy="true">
          {Array.from({ length: 4 }).map((_, i) => <Skeleton key={i} className="mdt-h-14 mdt-w-full" />)}
        </div>
      ) : items.length === 0 ? (
        <EmptyState title={t('targets.empty_title')} description={t('targets.empty_description')} />
      ) : (
        <div className="mdt-overflow-x-auto mdt-rounded-md mdt-border mdt-border-border">
          <table className="mdt-w-full mdt-text-sm">
            <thead>
              <tr className="mdt-border-b mdt-border-border mdt-bg-muted/50">
                <th className="mdt-px-4 mdt-py-3 mdt-text-left mdt-font-medium">{t('fields.priority')}</th>
                <th className="mdt-px-4 mdt-py-3 mdt-text-left mdt-font-medium">{t('fields.response_target')}</th>
                <th className="mdt-px-4 mdt-py-3 mdt-text-left mdt-font-medium">{t('fields.resolution_target')}</th>
                <th className="mdt-px-4 mdt-py-3 mdt-text-left mdt-font-medium">{t('fields.mode')}</th>
                <th className="mdt-px-4 mdt-py-3 mdt-text-right mdt-font-medium">{t('fields.actions')}</th>
              </tr>
            </thead>
            <tbody>
              {items.map((tgt: SLATarget) => (
                <tr key={tgt.id} className="mdt-border-b mdt-border-border last:mdt-border-0 hover:mdt-bg-muted/30">
                  <td className="mdt-px-4 mdt-py-3"><StatusBadge label={t(`priority.${tgt.priority}`)} variant={PRIORITY_VARIANT[tgt.priority as keyof typeof PRIORITY_VARIANT] ?? 'info'} /></td>
                  <td className="mdt-px-4 mdt-py-3 mdt-text-muted-foreground">{tgt.response_target_minutes} {t('fields.min')}</td>
                  <td className="mdt-px-4 mdt-py-3 mdt-text-muted-foreground">{tgt.resolution_target_minutes} {t('fields.min')}</td>
                  <td className="mdt-px-4 mdt-py-3 mdt-text-muted-foreground">{t(`mode.${tgt.mode}`)}</td>
                  <td className="mdt-px-4 mdt-py-3 mdt-text-right mdt-space-x-2">
                    <button type="button" onClick={() => handleEdit(tgt)} className="mdt-text-sm mdt-text-primary hover:mdt-underline">{t('actions.edit')}</button>
                    <button type="button" onClick={() => setDeleteTarget(tgt)} className="mdt-text-sm mdt-text-destructive hover:mdt-underline">{t('actions.delete')}</button>
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      )}
      <ConfirmDialog open={deleteTarget !== null} title={t('delete_dialog.title')}
        description={t('delete_dialog.description', { name: deleteTarget?.priority })}
        onConfirm={() => { if (deleteTarget) deleteTargetMut.mutate(deleteTarget.id); }}
        onCancel={() => setDeleteTarget(null)} isLoading={deleteTargetMut.isPending} destructive
      />
    </div>
  );
}

SLATargetPage.displayName = 'SLATargetPage';
export default SLATargetPage;
