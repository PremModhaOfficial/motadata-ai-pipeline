// [traces-to: FE-FND-03.1]
import React, { forwardRef } from 'react';
import { useTranslation } from 'react-i18next';
import { cn } from '@/utils/cn';
import type { PermissionGroup } from '../types';

export interface PermissionMatrixProps extends React.HTMLAttributes<HTMLDivElement> {
  permissionGroups?: PermissionGroup[];
  selectedPermissionIds?: string[];
  onTogglePermission?: (permissionId: string) => void;
  disabled?: boolean;
}

const PermissionMatrix = forwardRef<HTMLDivElement, PermissionMatrixProps>(
  ({
    className,
    permissionGroups: _permissionGroups,
    selectedPermissionIds: _selectedPermissionIds,
    onTogglePermission: _onTogglePermission,
    disabled: _disabled,
    ...props
  }, ref) => {
    const { t } = useTranslation('roles');

    // TODO: Render permission grid with checkboxes when implementing US-FND-03.1.02
    return (
      <div
        ref={ref}
        className={cn('mdt-w-full', className)}
        role="grid"
        aria-label={t('permission_matrix_label', 'Permission matrix')}
        {...props}
      >
        <p className="mdt-text-sm mdt-text-muted-foreground">
          {t('permission_matrix_placeholder', 'Permission matrix')}
        </p>
      </div>
    );
  },
);

PermissionMatrix.displayName = 'PermissionMatrix';

export { PermissionMatrix };
