// [traces-to: FE-FND-03.0, FE-FND-03.1]
import React, { useState, useCallback } from 'react';
import { useNavigate } from 'react-router-dom';
import { useTranslation } from 'react-i18next';
import { useQueryClient } from '@tanstack/react-query';
import { useRoles, useDeleteRole, roleKeys } from '../services/roles-api';
import type { Role } from '../types';
import { PageHeader } from '@/components/common/PageHeader';
import { StatusBadge } from '@/components/common/StatusBadge';
import { Skeleton } from '@/components/common/Skeleton';
import { EmptyState } from '@/components/common/EmptyState';
import { ConfirmDialog } from '@/components/common/ConfirmDialog';
import { cn } from '@/utils/cn';

function RoleManagementPage(): React.JSX.Element {
  const { t } = useTranslation('roles');
  const navigate = useNavigate();
  const queryClient = useQueryClient();
  const { data, isLoading, isError, error } = useRoles();
  const [deleteTarget, setDeleteTarget] = useState<Role | null>(null);

  const deleteRole = useDeleteRole({
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: roleKeys.lists() });
      setDeleteTarget(null);
    },
  });

  const handleRowClick = useCallback((id: string) => {
    navigate(`/roles/${id}`);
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
          <button
            type="button"
            onClick={() => navigate('/roles/create')}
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
          {Array.from({ length: 5 }).map((_, i) => (
            <Skeleton key={i} className="mdt-h-12 mdt-w-full" />
          ))}
        </div>
      ) : items.length === 0 ? (
        <EmptyState
          title={t('list.empty_title')}
          description={t('list.empty_description')}
          action={
            <button type="button" onClick={() => navigate('/roles/create')}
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
                <th className="mdt-px-4 mdt-py-3 mdt-text-left mdt-font-medium">{t('fields.description')}</th>
                <th className="mdt-px-4 mdt-py-3 mdt-text-left mdt-font-medium">{t('fields.user_count')}</th>
                <th className="mdt-px-4 mdt-py-3 mdt-text-left mdt-font-medium">{t('fields.type')}</th>
                <th className="mdt-px-4 mdt-py-3 mdt-text-right mdt-font-medium">{t('fields.actions')}</th>
              </tr>
            </thead>
            <tbody>
              {items.map((role: Role) => (
                <tr
                  key={role.id}
                  onClick={() => handleRowClick(role.id)}
                  onKeyDown={(e) => { if (e.key === 'Enter') handleRowClick(role.id); }}
                  tabIndex={0}
                  role="link"
                  className="mdt-cursor-pointer mdt-border-b mdt-border-border last:mdt-border-0 hover:mdt-bg-muted/30"
                >
                  <td className="mdt-px-4 mdt-py-3 mdt-font-medium mdt-text-foreground">{role.name}</td>
                  <td className="mdt-px-4 mdt-py-3 mdt-text-muted-foreground">{role.description ?? '-'}</td>
                  <td className="mdt-px-4 mdt-py-3 mdt-text-muted-foreground">{role.user_count}</td>
                  <td className="mdt-px-4 mdt-py-3">
                    <StatusBadge
                      label={role.is_system ? t('badge.system') : t('badge.custom')}
                      variant={role.is_system ? 'info' : 'active'}
                    />
                  </td>
                  <td className="mdt-px-4 mdt-py-3 mdt-text-right">
                    {!role.is_system && (
                      <button
                        type="button"
                        onClick={(e) => { e.stopPropagation(); setDeleteTarget(role); }}
                        className="mdt-text-sm mdt-text-destructive hover:mdt-underline"
                      >
                        {t('actions.delete')}
                      </button>
                    )}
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
        onConfirm={() => { if (deleteTarget) deleteRole.mutate(deleteTarget.id); }}
        onCancel={() => setDeleteTarget(null)}
        isLoading={deleteRole.isPending}
        destructive
      />
    </div>
  );
}

RoleManagementPage.displayName = 'RoleManagementPage';
export default RoleManagementPage;
