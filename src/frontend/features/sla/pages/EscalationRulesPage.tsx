// [traces-to: FE-INC-05.3]
import React, { useState } from 'react';
import { useTranslation } from 'react-i18next';
import { useForm } from 'react-hook-form';
import { zodResolver } from '@hookform/resolvers/zod';
import { useQueryClient } from '@tanstack/react-query';
import {
  useEscalationRules, useCreateEscalationRule, useDeleteEscalationRule, escalationKeys,
} from '../services/escalation-api';
import { escalationRuleFormSchema, type EscalationRuleFormValues, type EscalationRule } from '../types';
import { Skeleton } from '@/components/common/Skeleton';
import { EmptyState } from '@/components/common/EmptyState';
import { ConfirmDialog } from '@/components/common/ConfirmDialog';
import { StatusBadge } from '@/components/common/StatusBadge';
import { cn } from '@/utils/cn';

function EscalationRulesPage(): React.JSX.Element {
  const { t } = useTranslation('sla');
  const queryClient = useQueryClient();
  const { data, isLoading } = useEscalationRules();
  const [showForm, setShowForm] = useState(false);
  const [deleteTarget, setDeleteTarget] = useState<EscalationRule | null>(null);

  const invalidate = () => queryClient.invalidateQueries({ queryKey: escalationKeys.lists() });
  const createRule = useCreateEscalationRule({ onSuccess: () => { invalidate(); setShowForm(false); reset(); } });
  const deleteRule = useDeleteEscalationRule({ onSuccess: () => { invalidate(); setDeleteTarget(null); } });

  const { register, handleSubmit, reset, formState: { errors } } = useForm<EscalationRuleFormValues>({
    resolver: zodResolver(escalationRuleFormSchema),
    defaultValues: {
      name: '', sla_type: 'response', threshold_percent: 80,
      levels: [{ level: 1, notify_user_ids: [], notify_group_ids: [], action: 'notify' }],
    },
  });

  const inputClass = cn(
    'mdt-mt-1 mdt-w-full mdt-rounded-md mdt-border mdt-border-input mdt-bg-background mdt-px-3 mdt-py-2',
    'mdt-text-sm focus:mdt-outline-none focus:mdt-ring-2 focus:mdt-ring-ring',
  );

  const items = data?.items ?? [];

  return (
    <div>
      <div className="mdt-mb-4 mdt-flex mdt-items-center mdt-justify-between">
        <h2 className="mdt-text-lg mdt-font-semibold mdt-text-foreground">{t('escalation.title')}</h2>
        <button type="button" onClick={() => setShowForm((v) => !v)}
          className="mdt-rounded-md mdt-bg-primary mdt-px-3 mdt-py-1.5 mdt-text-sm mdt-font-medium mdt-text-primary-foreground hover:mdt-bg-primary/90"
        >{showForm ? t('actions.cancel') : t('escalation.add')}</button>
      </div>
      {showForm && (
        <form onSubmit={handleSubmit((d) => createRule.mutate(d))} className="mdt-mb-6 mdt-space-y-4 mdt-rounded-md mdt-border mdt-border-border mdt-p-4 mdt-max-w-lg">
          <div>
            <label htmlFor="esc-name" className="mdt-block mdt-text-sm mdt-font-medium mdt-text-foreground">{t('fields.name')}</label>
            <input id="esc-name" {...register('name')} className={cn(inputClass, errors.name && 'mdt-border-destructive')} />
            {errors.name && <p className="mdt-mt-1 mdt-text-xs mdt-text-destructive">{t(errors.name.message ?? '')}</p>}
          </div>
          <div className="mdt-grid mdt-grid-cols-2 mdt-gap-4">
            <div>
              <label htmlFor="esc-type" className="mdt-block mdt-text-sm mdt-font-medium mdt-text-foreground">{t('fields.sla_type')}</label>
              <select id="esc-type" {...register('sla_type')} className={inputClass}>
                <option value="response">{t('sla_type.response')}</option>
                <option value="resolution">{t('sla_type.resolution')}</option>
              </select>
            </div>
            <div>
              <label htmlFor="esc-thresh" className="mdt-block mdt-text-sm mdt-font-medium mdt-text-foreground">{t('fields.threshold')}</label>
              <input id="esc-thresh" type="number" min={1} max={100} {...register('threshold_percent', { valueAsNumber: true })}
                className={cn(inputClass, errors.threshold_percent && 'mdt-border-destructive')} />
              <p className="mdt-mt-0.5 mdt-text-xs mdt-text-muted-foreground">{t('fields.percent')}</p>
            </div>
          </div>
          <div className="mdt-flex mdt-gap-2">
            <button type="submit" disabled={createRule.isPending}
              className="mdt-rounded-md mdt-bg-primary mdt-px-4 mdt-py-2 mdt-text-sm mdt-font-medium mdt-text-primary-foreground hover:mdt-bg-primary/90 disabled:mdt-opacity-50"
            >{createRule.isPending ? t('status.saving') : t('actions.create')}</button>
            <button type="button" onClick={() => { setShowForm(false); reset(); }}
              className="mdt-rounded-md mdt-border mdt-border-border mdt-px-4 mdt-py-2 mdt-text-sm mdt-font-medium mdt-text-foreground hover:mdt-bg-accent"
            >{t('actions.cancel')}</button>
          </div>
          {createRule.isError && <p className="mdt-text-sm mdt-text-destructive" role="alert">{createRule.error?.message}</p>}
        </form>
      )}
      {isLoading ? (
        <div className="mdt-space-y-3" aria-busy="true">
          {Array.from({ length: 3 }).map((_, i) => <Skeleton key={i} className="mdt-h-14 mdt-w-full" />)}
        </div>
      ) : items.length === 0 ? (
        <EmptyState title={t('escalation.empty_title')} description={t('escalation.empty_description')} />
      ) : (
        <div className="mdt-overflow-x-auto mdt-rounded-md mdt-border mdt-border-border">
          <table className="mdt-w-full mdt-text-sm">
            <thead>
              <tr className="mdt-border-b mdt-border-border mdt-bg-muted/50">
                <th className="mdt-px-4 mdt-py-3 mdt-text-left mdt-font-medium">{t('fields.name')}</th>
                <th className="mdt-px-4 mdt-py-3 mdt-text-left mdt-font-medium">{t('fields.sla_type')}</th>
                <th className="mdt-px-4 mdt-py-3 mdt-text-left mdt-font-medium">{t('fields.threshold')}</th>
                <th className="mdt-px-4 mdt-py-3 mdt-text-left mdt-font-medium">{t('fields.levels')}</th>
                <th className="mdt-px-4 mdt-py-3 mdt-text-left mdt-font-medium">{t('fields.status')}</th>
                <th className="mdt-px-4 mdt-py-3 mdt-text-right mdt-font-medium">{t('fields.actions')}</th>
              </tr>
            </thead>
            <tbody>
              {items.map((rule: EscalationRule) => (
                <tr key={rule.id} className="mdt-border-b mdt-border-border last:mdt-border-0 hover:mdt-bg-muted/30">
                  <td className="mdt-px-4 mdt-py-3 mdt-font-medium mdt-text-foreground">{rule.name}</td>
                  <td className="mdt-px-4 mdt-py-3 mdt-text-muted-foreground">{t(`sla_type.${rule.sla_type}`)}</td>
                  <td className="mdt-px-4 mdt-py-3 mdt-text-muted-foreground">{rule.threshold_percent}%</td>
                  <td className="mdt-px-4 mdt-py-3 mdt-text-muted-foreground">{rule.levels.length}</td>
                  <td className="mdt-px-4 mdt-py-3">
                    <StatusBadge label={rule.is_active ? t('badge.active') : t('badge.inactive')} variant={rule.is_active ? 'active' : 'inactive'} />
                  </td>
                  <td className="mdt-px-4 mdt-py-3 mdt-text-right">
                    <button type="button" onClick={() => setDeleteTarget(rule)} className="mdt-text-sm mdt-text-destructive hover:mdt-underline">{t('actions.delete')}</button>
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      )}
      <ConfirmDialog open={deleteTarget !== null} title={t('delete_dialog.title')}
        description={t('delete_dialog.description', { name: deleteTarget?.name })}
        onConfirm={() => { if (deleteTarget) deleteRule.mutate(deleteTarget.id); }}
        onCancel={() => setDeleteTarget(null)} isLoading={deleteRule.isPending} destructive
      />
    </div>
  );
}

EscalationRulesPage.displayName = 'EscalationRulesPage';
export default EscalationRulesPage;
