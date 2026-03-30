// [traces-to: FE-FND-03.0, FE-FND-03.1]
import React, { useState } from 'react';
import { useParams, useNavigate } from 'react-router-dom';
import { useTranslation } from 'react-i18next';
import { useForm } from 'react-hook-form';
import { zodResolver } from '@hookform/resolvers/zod';
import { useQueryClient } from '@tanstack/react-query';
import { useRole, useUpdateRole, useDeleteRole, roleKeys } from '../services/roles-api';
import { roleFormSchema, type RoleFormValues } from '../types';
import { PageHeader } from '@/components/common/PageHeader';
import { Skeleton } from '@/components/common/Skeleton';
import { StatusBadge } from '@/components/common/StatusBadge';
import { ConfirmDialog } from '@/components/common/ConfirmDialog';
import { cn } from '@/utils/cn';

function RoleDetailPage(): React.JSX.Element {
  const { id = '' } = useParams<{ id: string }>();
  const { t } = useTranslation('roles');
  const navigate = useNavigate();
  const queryClient = useQueryClient();
  const { data: role, isLoading, isError, error } = useRole(id);
  const [editing, setEditing] = useState(false);
  const [showDelete, setShowDelete] = useState(false);

  const updateRole = useUpdateRole({
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: roleKeys.detail(id) });
      setEditing(false);
    },
  });
  const deleteRole = useDeleteRole({
    onSuccess: () => navigate('/roles'),
  });

  const { register, handleSubmit, formState: { errors } } = useForm<RoleFormValues>({
    resolver: zodResolver(roleFormSchema),
    values: role ? { name: role.name, description: role.description ?? '', permissions: role.permissions.map((p) => p.id) } : undefined,
  });

  const onSubmit = (data: RoleFormValues) => {
    updateRole.mutate({ id, data });
  };

  if (isLoading) {
    return (
      <div className="mdt-p-6 mdt-space-y-4" aria-busy="true">
        <Skeleton className="mdt-h-8 mdt-w-64" />
        <Skeleton className="mdt-h-4 mdt-w-96" />
        <Skeleton className="mdt-h-40 mdt-w-full mdt-max-w-2xl" />
      </div>
    );
  }

  if (isError || !role) {
    return (
      <div className="mdt-p-6">
        <PageHeader title={t('detail.title')} />
        <p className="mdt-text-sm mdt-text-destructive" role="alert">
          {error?.message ?? t('errors.load_failed')}
        </p>
      </div>
    );
  }

  return (
    <div className="mdt-p-6">
      <PageHeader
        title={role.name}
        description={role.description}
        actions={
          <div className="mdt-flex mdt-gap-2">
            {!role.is_system && (
              <>
                <button type="button" onClick={() => setEditing((v) => !v)}
                  className="mdt-rounded-md mdt-border mdt-border-border mdt-px-4 mdt-py-2 mdt-text-sm mdt-font-medium mdt-text-foreground hover:mdt-bg-accent"
                >
                  {editing ? t('actions.cancel') : t('actions.edit')}
                </button>
                <button type="button" onClick={() => setShowDelete(true)}
                  className="mdt-rounded-md mdt-bg-destructive mdt-px-4 mdt-py-2 mdt-text-sm mdt-font-medium mdt-text-destructive-foreground hover:mdt-bg-destructive/90"
                >
                  {t('actions.delete')}
                </button>
              </>
            )}
          </div>
        }
      />
      <div className="mdt-mb-4 mdt-flex mdt-items-center mdt-gap-3">
        <StatusBadge label={role.is_system ? t('badge.system') : t('badge.custom')} variant={role.is_system ? 'info' : 'active'} />
        <span className="mdt-text-sm mdt-text-muted-foreground">
          {t('detail.user_count', { count: role.user_count })}
        </span>
      </div>
      {editing ? (
        <form onSubmit={handleSubmit(onSubmit)} className="mdt-max-w-2xl mdt-space-y-4">
          <div>
            <label htmlFor="edit-name" className="mdt-block mdt-text-sm mdt-font-medium mdt-text-foreground">{t('fields.name')}</label>
            <input id="edit-name" {...register('name')} className={cn(
              'mdt-mt-1 mdt-w-full mdt-rounded-md mdt-border mdt-border-input mdt-bg-background mdt-px-3 mdt-py-2 mdt-text-sm',
              'focus:mdt-outline-none focus:mdt-ring-2 focus:mdt-ring-ring',
              errors.name && 'mdt-border-destructive',
            )} />
            {errors.name && <p className="mdt-mt-1 mdt-text-xs mdt-text-destructive">{t(errors.name.message ?? '')}</p>}
          </div>
          <div>
            <label htmlFor="edit-desc" className="mdt-block mdt-text-sm mdt-font-medium mdt-text-foreground">{t('fields.description')}</label>
            <textarea id="edit-desc" rows={3} {...register('description')} className={cn(
              'mdt-mt-1 mdt-w-full mdt-rounded-md mdt-border mdt-border-input mdt-bg-background mdt-px-3 mdt-py-2 mdt-text-sm',
              'focus:mdt-outline-none focus:mdt-ring-2 focus:mdt-ring-ring',
            )} />
          </div>
          <button type="submit" disabled={updateRole.isPending} className={cn(
            'mdt-rounded-md mdt-bg-primary mdt-px-4 mdt-py-2 mdt-text-sm mdt-font-medium mdt-text-primary-foreground',
            'hover:mdt-bg-primary/90 disabled:mdt-opacity-50',
          )}>
            {updateRole.isPending ? t('status.saving') : t('actions.save')}
          </button>
          {updateRole.isError && <p className="mdt-text-sm mdt-text-destructive" role="alert">{updateRole.error?.message}</p>}
        </form>
      ) : (
        <div className="mdt-max-w-2xl">
          <h2 className="mdt-mb-3 mdt-text-sm mdt-font-semibold mdt-text-foreground">{t('detail.permissions_heading')}</h2>
          <div className="mdt-flex mdt-flex-wrap mdt-gap-2">
            {role.permissions.map((perm) => (
              <span key={perm.id} className="mdt-rounded-full mdt-border mdt-border-border mdt-bg-muted/50 mdt-px-3 mdt-py-1 mdt-text-xs mdt-text-foreground">
                {perm.resource}.{perm.action}
              </span>
            ))}
          </div>
        </div>
      )}
      <ConfirmDialog
        open={showDelete}
        title={t('delete_dialog.title')}
        description={t('delete_dialog.description', { name: role.name })}
        onConfirm={() => deleteRole.mutate(id)}
        onCancel={() => setShowDelete(false)}
        isLoading={deleteRole.isPending}
        destructive
      />
    </div>
  );
}

RoleDetailPage.displayName = 'RoleDetailPage';
export default RoleDetailPage;
