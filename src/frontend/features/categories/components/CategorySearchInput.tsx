// [traces-to: FE-INC-02.1]
import React, { forwardRef } from 'react';
import { useTranslation } from 'react-i18next';
import { cn } from '@/utils/cn';

export interface CategorySearchInputProps extends React.HTMLAttributes<HTMLDivElement> {
  value?: string;
  onSearchChange?: (value: string) => void;
}

const CategorySearchInput = forwardRef<HTMLDivElement, CategorySearchInputProps>(
  ({ className, value: _value, onSearchChange: _onSearchChange, ...props }, ref) => {
    const { t } = useTranslation('categories');

    return (
      <div ref={ref} className={cn('mdt-w-full mdt-max-w-sm', className)} role="search" aria-label={t('search_label', 'Search categories')} {...props}>
        <div className="mdt-h-10 mdt-rounded-md mdt-border mdt-border-input mdt-bg-background mdt-px-3" />
      </div>
    );
  },
);

CategorySearchInput.displayName = 'CategorySearchInput';

export { CategorySearchInput };
