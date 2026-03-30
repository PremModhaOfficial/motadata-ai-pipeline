// [traces-to: FE-FND-02.1, FE-FND-02.2, FE-FND-02.3]
import React, { useState, useMemo } from 'react';
import { Link, useNavigate } from 'react-router-dom';
import { useTranslation } from 'react-i18next';
import { cn } from '@/utils/cn';
import { PageHeader } from '@/components/common/PageHeader';
import { Skeleton } from '@/components/common/Skeleton';
import { EmptyState } from '@/components/common/EmptyState';
import { StatusBadge } from '@/components/common/StatusBadge';
import { useUsers } from '../services/users-api';
import { formatDate } from '@/utils/format';
import type { UserStatus } from '../types';

const STATUS_VARIANT: Record<UserStatus, 'active' | 'inactive' | 'error'> = {
  active: 'active',
  inactive: 'inactive',
  locked: 'error',
};

function UserManagementPage(): React.JSX.Element {
  const { t } = useTranslation('users');
  const navigate = useNavigate();
  const [search, setSearch] = useState('');
  const [debouncedSearch, setDebouncedSearch] = useState('');

  const debounceRef = React.useRef<ReturnType<typeof setTimeout>>();

  const handleSearch = (value: string) => {
    setSearch(value);
    clearTimeout(debounceRef.current);
    debounceRef.current = setTimeout(() => setDebouncedSearch(value), 300);
  };

  React.useEffect(() => {
    return () => clearTimeout(debounceRef.current);
  }, []);

  const filters = useMemo(
    () => (debouncedSearch ? { search: debouncedSearch } : {}),
    [debouncedSearch],
  );

  const { data, isLoading, isError, error } = useUsers(filters);
  const users = data?.items ?? [];

  if (isError) {
    return (
      <div className="mdt-p-6">
        <PageHeader title={t('management.title')} description={t('management.description')} />
        <div role="alert" className="mdt-rounded-md mdt-border mdt-border-destructive/50 mdt-bg-destructive/10 mdt-p-4 mdt-text-sm mdt-text-destructive">
          {error?.message ?? t('errors.load_failed')}
        </div>
      </div>
    );
  }

  return (
    <div className="mdt-p-6">
      <PageHeader
        title={t('management.title')}
        description={t('management.description')}
        actions={
          <Link
            to="/users/create"
            className="mdt-rounded-md mdt-bg-primary mdt-px-4 mdt-py-2 mdt-text-sm mdt-font-medium mdt-text-primary-foreground hover:mdt-bg-primary/90"
          >
            {t('management.create_user')}
          </Link>
        }
      />

      <div className="mdt-mb-4">
        <input
          type="search"
          value={search}
          onChange={(e) => handleSearch(e.target.value)}
          placeholder={t('management.search_placeholder')}
          aria-label={t('management.search_placeholder')}
          className={cn(
            'mdt-w-full mdt-max-w-sm mdt-rounded-md mdt-border mdt-border-input mdt-bg-background mdt-px-3 mdt-py-2 mdt-text-sm mdt-text-foreground',
            'placeholder:mdt-text-muted-foreground focus:mdt-outline-none focus:mdt-ring-2 focus:mdt-ring-ring',
          )}
        />
      </div>

      {isLoading ? (
        <div className="mdt-space-y-3">
          {Array.from({ length: 5 }).map((_, i) => (
            <Skeleton key={i} className="mdt-h-12 mdt-w-full" />
          ))}
        </div>
      ) : users.length === 0 ? (
        <EmptyState
          title={t('management.empty_title')}
          description={t('management.empty_description')}
          action={
            <Link
              to="/users/create"
              className="mdt-rounded-md mdt-bg-primary mdt-px-4 mdt-py-2 mdt-text-sm mdt-font-medium mdt-text-primary-foreground hover:mdt-bg-primary/90"
            >
              {t('management.create_user')}
            </Link>
          }
        />
      ) : (
        <div className="mdt-overflow-x-auto mdt-rounded-md mdt-border mdt-border-border">
          <table className="mdt-w-full mdt-text-sm">
            <thead>
              <tr className="mdt-border-b mdt-border-border mdt-bg-muted/50">
                <th className="mdt-px-4 mdt-py-3 mdt-text-left mdt-font-medium mdt-text-muted-foreground">{t('fields.name')}</th>
                <th className="mdt-px-4 mdt-py-3 mdt-text-left mdt-font-medium mdt-text-muted-foreground">{t('fields.email')}</th>
                <th className="mdt-px-4 mdt-py-3 mdt-text-left mdt-font-medium mdt-text-muted-foreground">{t('fields.status')}</th>
                <th className="mdt-px-4 mdt-py-3 mdt-text-left mdt-font-medium mdt-text-muted-foreground">{t('fields.roles')}</th>
                <th className="mdt-px-4 mdt-py-3 mdt-text-left mdt-font-medium mdt-text-muted-foreground">{t('fields.last_login')}</th>
              </tr>
            </thead>
            <tbody>
              {users.map((user) => (
                <tr
                  key={user.id}
                  onClick={() => navigate(`/users/${user.id}`)}
                  className="mdt-cursor-pointer mdt-border-b mdt-border-border last:mdt-border-0 hover:mdt-bg-accent/50"
                  role="link"
                  tabIndex={0}
                  onKeyDown={(e) => { if (e.key === 'Enter') navigate(`/users/${user.id}`); }}
                >
                  <td className="mdt-px-4 mdt-py-3 mdt-font-medium mdt-text-foreground">
                    {user.first_name} {user.last_name}
                  </td>
                  <td className="mdt-px-4 mdt-py-3 mdt-text-muted-foreground">{user.email}</td>
                  <td className="mdt-px-4 mdt-py-3">
                    <StatusBadge label={t(`status.${user.status}`)} variant={STATUS_VARIANT[user.status]} />
                  </td>
                  <td className="mdt-px-4 mdt-py-3 mdt-text-muted-foreground">
                    {user.roles.map((r) => r.name).join(', ') || '-'}
                  </td>
                  <td className="mdt-px-4 mdt-py-3 mdt-text-muted-foreground">
                    {user.last_login_at ? formatDate(user.last_login_at, { format: 'relative' }) : '-'}
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      )}
    </div>
  );
}

UserManagementPage.displayName = 'UserManagementPage';

export default UserManagementPage;
