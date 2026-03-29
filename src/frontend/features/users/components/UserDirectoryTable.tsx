// [traces-to: FE-FND-02.3]
import React, { forwardRef } from 'react';
import { useTranslation } from 'react-i18next';
import { cn } from '@/utils/cn';
import type { User, UserListFilters } from '../types';

export interface UserDirectoryTableProps extends React.HTMLAttributes<HTMLDivElement> {
  users?: User[];
  isLoading?: boolean;
  filters?: UserListFilters;
  onRowClick?: (userId: string) => void;
  onSort?: (column: string, direction: 'asc' | 'desc') => void;
}

const UserDirectoryTable = forwardRef<HTMLDivElement, UserDirectoryTableProps>(
  ({
    className,
    users: _users,
    isLoading: _isLoading,
    filters: _filters,
    onRowClick: _onRowClick,
    onSort: _onSort,
    ...props
  }, ref) => {
    const { t } = useTranslation('users');

    // TODO: Wire with DuckDB for client-side sort/filter (listing data layer)
    return (
      <div
        ref={ref}
        className={cn('mdt-w-full', className)}
        role="table"
        aria-label={t('user_directory_label', 'User directory')}
        {...props}
      >
        <p className="mdt-text-sm mdt-text-muted-foreground">
          {t('directory_placeholder', 'User directory table')}
        </p>
      </div>
    );
  },
);

UserDirectoryTable.displayName = 'UserDirectoryTable';

export { UserDirectoryTable };
