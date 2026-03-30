// [traces-to: FE-FND-03.0, FE-FND-03.1]
import React, { useMemo } from 'react';
import { useNavigate } from 'react-router-dom';
import { useTranslation } from 'react-i18next';
import { useForm } from 'react-hook-form';
import { zodResolver } from '@hookform/resolvers/zod';
import { usePermissions, useCreateRole } from '../services/roles-api';
import { roleFormSchema, type RoleFormValues, type Permission, type PermissionGroup } from '../types';
import { PageHeader } from '@/components/common/PageHeader';
import { Skeleton } from '@/components/common/Skeleton';
import { cn } from '@/utils/cn';

function RoleCreatePage(): React.JSX.Element {
  const { t } = useTranslation('roles');
  const navigate = useNavigate();
  const { data: permissions, isLoading: permLoading } = usePermissions();
  const createRole = useCreateRole({ onSuccess: () => navigate('/roles') });

  const { register, handleSubmit, formState: { errors, isSubmitting }, setValue, watch } = useForm<RoleFormValues>({
    resolver: zodResolver(roleFormSchema),
    defaultValues: { name: '', description: '', permissions: [] },
  });

  const selectedPerms = watch('permissions');

  const grouped = useMemo<PermissionGroup[]>(() => {
    if (!permissions) return [];
    const map = new Map<string, Permission[]>();
    for (const p of permissions) {
      const list = map.get(p.resource) ?? [];
      list.push(p);
      map.set(p.resource, list);
    }
    return Array.from(map.entries()).map(([resource, perms]) => ({ resource, permissions: perms }));
  }, [permissions]);

  const togglePermission = (id: string) => {
    const current = selectedPerms ?? [];
    const next = current.includes(id) ? current.filter((p) => p !== id) : [...current, id];
    setValue('permissions', next, { shouldValidate: true });
  };

  const onSubmit = (data: RoleFormValues) => {
    createRole.mutate(data);
  };

  return (
    <div className="mdt-p-6">
      <PageHeader title={t('create.title')} description={t('create.description')} />
      <form onSubmit={handleSubmit(onSubmit)} className="mdt-max-w-2xl mdt-space-y-6">
        <div>
          <label htmlFor="role-name" className="mdt-block mdt-text-sm mdt-font-medium mdt-text-foreground">
            {t('fields.name')}
          </label>
          <input
            id="role-name"
            {...register('name')}
            className={cn(
              'mdt-mt-1 mdt-w-full mdt-rounded-md mdt-border mdt-border-input mdt-bg-background mdt-px-3 mdt-py-2',
              'mdt-text-sm focus:mdt-outline-none focus:mdt-ring-2 focus:mdt-ring-ring',
              errors.name && 'mdt-border-destructive',
            )}
          />
          {errors.name && <p className="mdt-mt-1 mdt-text-xs mdt-text-destructive">{t(errors.name.message ?? '')}</p>}
        </div>
        <div>
          <label htmlFor="role-desc" className="mdt-block mdt-text-sm mdt-font-medium mdt-text-foreground">
            {t('fields.description')}
          </label>
          <textarea
            id="role-desc"
            rows={3}
            {...register('description')}
            className={cn(
              'mdt-mt-1 mdt-w-full mdt-rounded-md mdt-border mdt-border-input mdt-bg-background mdt-px-3 mdt-py-2',
              'mdt-text-sm focus:mdt-outline-none focus:mdt-ring-2 focus:mdt-ring-ring',
            )}
          />
        </div>
        <fieldset>
          <legend className="mdt-text-sm mdt-font-medium mdt-text-foreground mdt-mb-3">{t('fields.permissions')}</legend>
          {errors.permissions && (
            <p className="mdt-mb-2 mdt-text-xs mdt-text-destructive">{t(errors.permissions.message ?? '')}</p>
          )}
          {permLoading ? (
            <div className="mdt-space-y-3" aria-busy="true">
              {Array.from({ length: 3 }).map((_, i) => <Skeleton key={i} className="mdt-h-20 mdt-w-full" />)}
            </div>
          ) : (
            <div className="mdt-space-y-4">
              {grouped.map((group) => (
                <div key={group.resource} className="mdt-rounded-md mdt-border mdt-border-border mdt-p-4">
                  <h3 className="mdt-mb-2 mdt-text-sm mdt-font-semibold mdt-text-foreground mdt-capitalize">
                    {group.resource}
                  </h3>
                  <div className="mdt-grid mdt-grid-cols-2 mdt-gap-2 sm:mdt-grid-cols-3">
                    {group.permissions.map((perm) => (
                      <label key={perm.id} className="mdt-flex mdt-items-center mdt-gap-2 mdt-text-sm mdt-cursor-pointer">
                        <input
                          type="checkbox"
                          checked={selectedPerms?.includes(perm.id) ?? false}
                          onChange={() => togglePermission(perm.id)}
                          className="mdt-rounded mdt-border-input"
                        />
                        <span className="mdt-text-foreground">{perm.action}</span>
                      </label>
                    ))}
                  </div>
                </div>
              ))}
            </div>
          )}
        </fieldset>
        <div className="mdt-flex mdt-gap-3">
          <button
            type="submit"
            disabled={isSubmitting || createRole.isPending}
            className={cn(
              'mdt-rounded-md mdt-bg-primary mdt-px-4 mdt-py-2',
              'mdt-text-sm mdt-font-medium mdt-text-primary-foreground',
              'hover:mdt-bg-primary/90 disabled:mdt-opacity-50',
            )}
          >
            {createRole.isPending ? t('status.saving') : t('actions.create')}
          </button>
          <button
            type="button"
            onClick={() => navigate('/roles')}
            className="mdt-rounded-md mdt-border mdt-border-border mdt-px-4 mdt-py-2 mdt-text-sm mdt-font-medium mdt-text-foreground hover:mdt-bg-accent"
          >
            {t('actions.cancel')}
          </button>
        </div>
        {createRole.isError && (
          <p className="mdt-text-sm mdt-text-destructive" role="alert">{createRole.error?.message ?? t('errors.create_failed')}</p>
        )}
      </form>
    </div>
  );
}

RoleCreatePage.displayName = 'RoleCreatePage';
export default RoleCreatePage;
