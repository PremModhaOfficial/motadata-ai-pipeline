// [traces-to: FE-FND-03.1]
import React, { forwardRef } from 'react';
import { useTranslation } from 'react-i18next';
import { cn } from '@/utils/cn';
import type { Role } from '../types';

export interface RoleTableProps extends React.HTMLAttributes<HTMLDivElement> {
  roles?: Role[];
  isLoading?: boolean;
  onRowClick?: (roleId: string) => void;
  onEdit?: (roleId: string) => void;
  onDelete?: (roleId: string) => void;
}

const RoleTable = forwardRef<HTMLDivElement, RoleTableProps>(
  ({ className, roles: _roles, isLoading: _isLoading, onRowClick: _onRowClick, onEdit: _onEdit, onDelete: _onDelete, ...props }, ref) => {
    const { t } = useTranslation('roles');

    // TODO: Wire with library Table when implementing US-FND-03.1.01
    return (
      <div
        ref={ref}
        className={cn('mdt-w-full', className)}
        role="table"
        aria-label={t('role_table_label', 'Roles')}
        {...props}
      >
        <p className="mdt-text-sm mdt-text-muted-foreground">
          {t('role_table_placeholder', 'Role table')}
        </p>
      </div>
    );
  },
);

RoleTable.displayName = 'RoleTable';

export { RoleTable };
