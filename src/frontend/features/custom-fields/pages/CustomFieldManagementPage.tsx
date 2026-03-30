// [traces-to: FE-INC-03.1, FE-INC-03.2]
import React, { useState, useCallback } from 'react';
import { useNavigate } from 'react-router-dom';
import { useTranslation } from 'react-i18next';
import { useQueryClient } from '@tanstack/react-query';
import { useCustomFields, useDeleteCustomField, customFieldKeys } from '../services/custom-fields-api';
import type { CustomField } from '../types';
import { PageHeader } from '@/components/common/PageHeader';
import { StatusBadge } from '@/components/common/StatusBadge';
import { Skeleton } from '@/components/common/Skeleton';
import { EmptyState } from '@/components/common/EmptyState';
import { ConfirmDialog } from '@/components/common/ConfirmDialog';
import { cn } from '@/utils/cn';

const VISIBILITY_VARIANT = {
  visible: 'active' as const,
  hidden: 'inactive' as const,
  read_only: 'warning' as const,
};

function CustomFieldManagementPage(): React.JSX.Element {
  const { t } = useTranslation('custom_fields');
  const navigate = useNavigate();
  const queryClient = useQueryClient();
  const { data, isLoading, isError, error } = useCustomFields();
  const [deleteTarget, setDeleteTarget] = useState<CustomField | null>(null);

  const deleteField = useDeleteCustomField({
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: customFieldKeys.lists() });
      setDeleteTarget(null);
    },
  });

  const handleEdit = useCallback((id: string) => {
    navigate(`/admin/custom-fields/${id}/edit`);
  }, [navigate]);

  if (isError) {
    return (
      <div className="mdt-p-6">
        <PageHeader title={t('list.title')} />
        <p className="mdt-text-sm mdt-text-destructive" role="alert">
          {error?.message ?? t('errors.load_failed')}
        </p>
      </div>
    );
  }

  const items = data?.items ?? [];

  return (
    <div className="mdt-p-6">
      <PageHeader
        title={t('list.title')}
        description={t('list.description')}
        actions={
          <button type="button" onClick={() => navigate('/admin/custom-fields/create')}
            className={cn(
              'mdt-rounded-md mdt-bg-primary mdt-px-4 mdt-py-2',
              'mdt-text-sm mdt-font-medium mdt-text-primary-foreground',
              'hover:mdt-bg-primary/90 focus-visible:mdt-outline-2',
            )}
          >
            {t('list.create_button')}
          </button>
        }
      />
      {isLoading ? (
        <div className="mdt-space-y-3" aria-busy="true">
          {Array.from({ length: 5 }).map((_, i) => <Skeleton key={i} className="mdt-h-12 mdt-w-full" />)}
        </div>
      ) : items.length === 0 ? (
        <EmptyState
          title={t('list.empty_title')}
          description={t('list.empty_description')}
          action={
            <button type="button" onClick={() => navigate('/admin/custom-fields/create')}
              className="mdt-rounded-md mdt-bg-primary mdt-px-4 mdt-py-2 mdt-text-sm mdt-font-medium mdt-text-primary-foreground hover:mdt-bg-primary/90"
            >
              {t('list.create_button')}
            </button>
          }
        />
      ) : (
        <div className="mdt-overflow-x-auto mdt-rounded-md mdt-border mdt-border-border">
          <table className="mdt-w-full mdt-text-sm">
            <thead>
              <tr className="mdt-border-b mdt-border-border mdt-bg-muted/50">
                <th className="mdt-px-4 mdt-py-3 mdt-text-left mdt-font-medium">{t('fields.name')}</th>
                <th className="mdt-px-4 mdt-py-3 mdt-text-left mdt-font-medium">{t('fields.type')}</th>
                <th className="mdt-px-4 mdt-py-3 mdt-text-left mdt-font-medium">{t('fields.label')}</th>
                <th className="mdt-px-4 mdt-py-3 mdt-text-left mdt-font-medium">{t('fields.required')}</th>
                <th className="mdt-px-4 mdt-py-3 mdt-text-left mdt-font-medium">{t('fields.visibility')}</th>
                <th className="mdt-px-4 mdt-py-3 mdt-text-right mdt-font-medium">{t('fields.actions')}</th>
              </tr>
            </thead>
            <tbody>
              {items.map((field: CustomField) => (
                <tr key={field.id} className="mdt-border-b mdt-border-border last:mdt-border-0 hover:mdt-bg-muted/30">
                  <td className="mdt-px-4 mdt-py-3 mdt-font-medium mdt-text-foreground">{field.name}</td>
                  <td className="mdt-px-4 mdt-py-3 mdt-text-muted-foreground">{t(`type.${field.type}`)}</td>
                  <td className="mdt-px-4 mdt-py-3 mdt-text-muted-foreground">{field.label}</td>
                  <td className="mdt-px-4 mdt-py-3">
                    <StatusBadge label={field.required ? t('badge.yes') : t('badge.no')} variant={field.required ? 'warning' : 'inactive'} />
                  </td>
                  <td className="mdt-px-4 mdt-py-3">
                    <StatusBadge label={t(`visibility.${field.visibility}`)} variant={VISIBILITY_VARIANT[field.visibility]} />
                  </td>
                  <td className="mdt-px-4 mdt-py-3 mdt-text-right mdt-space-x-2">
                    <button type="button" onClick={() => handleEdit(field.id)}
                      className="mdt-text-sm mdt-text-primary hover:mdt-underline"
                    >
                      {t('actions.edit')}
                    </button>
                    <button type="button" onClick={() => setDeleteTarget(field)}
                      className="mdt-text-sm mdt-text-destructive hover:mdt-underline"
                    >
                      {t('actions.delete')}
                    </button>
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      )}
      <ConfirmDialog
        open={deleteTarget !== null}
        title={t('delete_dialog.title')}
        description={t('delete_dialog.description', { name: deleteTarget?.name })}
        onConfirm={() => { if (deleteTarget) deleteField.mutate(deleteTarget.id); }}
        onCancel={() => setDeleteTarget(null)}
        isLoading={deleteField.isPending}
        destructive
      />
    </div>
  );
}

CustomFieldManagementPage.displayName = 'CustomFieldManagementPage';
export default CustomFieldManagementPage;
