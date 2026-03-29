// [traces-to: FE-FND-02.2]
import React, { forwardRef } from 'react';
import { useTranslation } from 'react-i18next';
import { cn } from '@/utils/cn';
import type { RoleSummary, GroupSummary } from '../types';

export interface UserRoleGroupPanelProps extends React.HTMLAttributes<HTMLDivElement> {
  roles?: RoleSummary[];
  groups?: GroupSummary[];
  userId?: string;
  onAssignRole?: (roleId: string) => void;
  onRemoveRole?: (roleId: string) => void;
  onAssignGroup?: (groupId: string) => void;
  onRemoveGroup?: (groupId: string) => void;
}

const UserRoleGroupPanel = forwardRef<HTMLDivElement, UserRoleGroupPanelProps>(
  ({
    className,
    roles: _roles,
    groups: _groups,
    userId: _userId,
    onAssignRole: _onAssignRole,
    onRemoveRole: _onRemoveRole,
    onAssignGroup: _onAssignGroup,
    onRemoveGroup: _onRemoveGroup,
    ...props
  }, ref) => {
    const { t } = useTranslation('users');

    // TODO: Render role/group lists with assign/remove actions
    return (
      <div
        ref={ref}
        className={cn(
          'mdt-rounded-lg mdt-border mdt-border-border mdt-bg-background mdt-p-4',
          className,
        )}
        aria-label={t('role_group_panel_label', 'Roles and groups')}
        {...props}
      >
        <p className="mdt-text-sm mdt-text-muted-foreground">
          {t('role_group_placeholder', 'User roles and groups panel')}
        </p>
      </div>
    );
  },
);

UserRoleGroupPanel.displayName = 'UserRoleGroupPanel';

export { UserRoleGroupPanel };
