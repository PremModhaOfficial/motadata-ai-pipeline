// [traces-to: FE-INC-02.2]
import React, { forwardRef } from 'react';
import { useTranslation } from 'react-i18next';
import { cn } from '@/utils/cn';

export interface CategoryRequirementToggleProps extends React.HTMLAttributes<HTMLDivElement> {
  isRequired?: boolean;
  onToggle?: (required: boolean) => void;
  disabled?: boolean;
}

const CategoryRequirementToggle = forwardRef<HTMLDivElement, CategoryRequirementToggleProps>(
  ({ className, isRequired: _isRequired, onToggle: _onToggle, disabled: _disabled, ...props }, ref) => {
    const { t } = useTranslation('categories');

    return (
      <div ref={ref} className={cn('mdt-flex mdt-items-center mdt-gap-2', className)} aria-label={t('requirement_toggle_label', 'Category requirement')} {...props}>
        <span className="mdt-text-sm mdt-text-muted-foreground">{t('requirement_placeholder', 'Category requirement toggle')}</span>
      </div>
    );
  },
);

CategoryRequirementToggle.displayName = 'CategoryRequirementToggle';

export { CategoryRequirementToggle };
