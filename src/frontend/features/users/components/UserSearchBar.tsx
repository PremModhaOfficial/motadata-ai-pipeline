// [traces-to: FE-FND-02.3]
import React, { forwardRef } from 'react';
import { useTranslation } from 'react-i18next';
import { cn } from '@/utils/cn';

export interface UserSearchBarProps extends React.HTMLAttributes<HTMLDivElement> {
  value?: string;
  onSearchChange?: (value: string) => void;
  placeholder?: string;
}

const UserSearchBar = forwardRef<HTMLDivElement, UserSearchBarProps>(
  ({ className, value: _value, onSearchChange: _onSearchChange, ...props }, ref) => {
    const { t } = useTranslation('users');

    // TODO: Wire debounced search input (300ms) when implementing US-FND-02.3.01
    return (
      <div
        ref={ref}
        className={cn('mdt-w-full mdt-max-w-sm', className)}
        role="search"
        aria-label={t('search_label', 'Search users')}
        {...props}
      >
        <div className="mdt-h-10 mdt-rounded-md mdt-border mdt-border-input mdt-bg-background mdt-px-3" />
      </div>
    );
  },
);

UserSearchBar.displayName = 'UserSearchBar';

export { UserSearchBar };
