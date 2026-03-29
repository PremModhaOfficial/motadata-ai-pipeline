// [traces-to: FE-FND-02.2]
import React, { useState } from 'react';
import { useParams, Link, useNavigate } from 'react-router-dom';
import { useTranslation } from 'react-i18next';
import { cn } from '@/utils/cn';
import { PageHeader } from '@/components/common/PageHeader';
import { Skeleton } from '@/components/common/Skeleton';
import { StatusBadge } from '@/components/common/StatusBadge';
import { ConfirmDialog } from '@/components/common/ConfirmDialog';
import { useUser, useDeactivateUser } from '../services/users-api';
import { formatDate } from '@/utils/format';
import type { UserStatus } from '../types';

const STATUS_VARIANT: Record<UserStatus, 'active' | 'inactive' | 'error'> = {
  active: 'active',
  inactive: 'inactive',
  locked: 'error',
};

function UserDetailPage(): React.JSX.Element {
  const { t } = useTranslation('users');
  const { id = '' } = useParams<{ id: string }>();
  const navigate = useNavigate();
  const [showDeactivate, setShowDeactivate] = useState(false);

  const { data: user, isLoading, isError, error } = useUser(id);
  const deactivateMutation = useDeactivateUser();

  const handleDeactivate = () => {
    deactivateMutation.mutate(id, {
      onSuccess: () => {
        setShowDeactivate(false);
        navigate('/users');
      },
    });
  };

  if (isLoading) {
    return (
      <div className="mdt-space-y-4 mdt-p-6">
        <Skeleton className="mdt-h-8 mdt-w-64" />
        <Skeleton className="mdt-h-48 mdt-w-full mdt-max-w-lg" />
      </div>
    );
  }

  if (isError || !user) {
    return (
      <div className="mdt-p-6">
        <div role="alert" className="mdt-rounded-md mdt-border mdt-border-destructive/50 mdt-bg-destructive/10 mdt-p-4 mdt-text-sm mdt-text-destructive">
          {error?.message ?? t('errors.load_failed')}
        </div>
      </div>
    );
  }

  const fields = [
    { label: t('fields.email'), value: user.email },
    { label: t('fields.phone'), value: user.phone ?? '-' },
    { label: t('fields.roles'), value: user.roles.map((r) => r.name).join(', ') || '-' },
    { label: t('fields.groups'), value: user.groups.map((g) => g.name).join(', ') || '-' },
    { label: t('fields.created_at'), value: formatDate(user.created_at, { format: 'datetime' }) },
    { label: t('fields.last_login'), value: user.last_login_at ? formatDate(user.last_login_at, { format: 'relative' }) : '-' },
  ];

  return (
    <div className="mdt-p-6">
      <PageHeader
        title={`${user.first_name} ${user.last_name}`}
        description={user.email}
        actions={
          <div className="mdt-flex mdt-gap-2">
            <Link
              to={`/users/${id}/edit`}
              className="mdt-rounded-md mdt-bg-primary mdt-px-4 mdt-py-2 mdt-text-sm mdt-font-medium mdt-text-primary-foreground hover:mdt-bg-primary/90"
            >
              {t('actions.edit')}
            </Link>
            {user.status === 'active' && (
              <button
                type="button"
                onClick={() => setShowDeactivate(true)}
                className={cn(
                  'mdt-rounded-md mdt-border mdt-border-destructive mdt-px-4 mdt-py-2 mdt-text-sm mdt-font-medium mdt-text-destructive',
                  'hover:mdt-bg-destructive/10',
                )}
              >
                {t('actions.deactivate')}
              </button>
            )}
          </div>
        }
      />

      <div className="mdt-mt-2 mdt-mb-6">
        <StatusBadge label={t(`status.${user.status}`)} variant={STATUS_VARIANT[user.status]} />
      </div>

      <div className="mdt-max-w-lg mdt-rounded-md mdt-border mdt-border-border mdt-bg-background">
        <dl className="mdt-divide-y mdt-divide-border">
          {fields.map((field) => (
            <div key={field.label} className="mdt-flex mdt-justify-between mdt-px-4 mdt-py-3">
              <dt className="mdt-text-sm mdt-font-medium mdt-text-muted-foreground">{field.label}</dt>
              <dd className="mdt-text-sm mdt-text-foreground">{field.value}</dd>
            </div>
          ))}
        </dl>
      </div>

      <ConfirmDialog
        open={showDeactivate}
        title={t('deactivate.title')}
        description={t('deactivate.description')}
        confirmLabel={t('actions.deactivate')}
        onConfirm={handleDeactivate}
        onCancel={() => setShowDeactivate(false)}
        isLoading={deactivateMutation.isPending}
        destructive
      />
    </div>
  );
}

UserDetailPage.displayName = 'UserDetailPage';

export default UserDetailPage;
