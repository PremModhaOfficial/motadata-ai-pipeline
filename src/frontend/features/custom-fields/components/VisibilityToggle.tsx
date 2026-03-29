// [traces-to: FE-INC-03.2]
import React, { forwardRef } from 'react';
import { useTranslation } from 'react-i18next';
import { cn } from '@/utils/cn';
import type { FieldVisibility } from '../types';

export interface VisibilityToggleProps extends React.HTMLAttributes<HTMLDivElement> {
  value?: FieldVisibility;
  onVisibilityChange?: (visibility: FieldVisibility) => void;
  disabled?: boolean;
}

const VisibilityToggle = forwardRef<HTMLDivElement, VisibilityToggleProps>(
  ({ className, value: _value, onVisibilityChange: _onVisibilityChange, disabled: _disabled, ...props }, ref) => {
    const { t } = useTranslation('custom-fields');

    return (
      <div ref={ref} className={cn('mdt-inline-flex mdt-items-center mdt-gap-2', className)} role="radiogroup" aria-label={t('visibility_label', 'Field visibility')} {...props}>
        <span className="mdt-text-sm mdt-text-muted-foreground">{t('visibility_placeholder', 'Visibility toggle')}</span>
      </div>
    );
  },
);

VisibilityToggle.displayName = 'VisibilityToggle';

export { VisibilityToggle };
