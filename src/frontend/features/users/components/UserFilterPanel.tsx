// [traces-to: FE-FND-02.3]
import React, { forwardRef } from 'react';
import { useTranslation } from 'react-i18next';
import { cn } from '@/utils/cn';
import type { UserListFilters, UserStatus } from '../types';

export interface UserFilterPanelProps extends React.HTMLAttributes<HTMLDivElement> {
  filters?: UserListFilters;
  onFilterChange?: (filters: UserListFilters) => void;
  statusOptions?: UserStatus[];
}

const UserFilterPanel = forwardRef<HTMLDivElement, UserFilterPanelProps>(
  ({ className, filters: _filters, onFilterChange: _onFilterChange, statusOptions: _statusOptions, ...props }, ref) => {
    const { t } = useTranslation('users');

    // TODO: Wire filter controls when implementing US-FND-02.3.02
    return (
      <div
        ref={ref}
        className={cn('mdt-flex mdt-items-center mdt-gap-2', className)}
        role="search"
        aria-label={t('filter_panel_label', 'User filters')}
        {...props}
      >
        <p className="mdt-text-sm mdt-text-muted-foreground">
          {t('filter_placeholder', 'User filter panel')}
        </p>
      </div>
    );
  },
);

UserFilterPanel.displayName = 'UserFilterPanel';

export { UserFilterPanel };
