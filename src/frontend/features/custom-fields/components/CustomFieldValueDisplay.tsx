// [traces-to: FE-INC-03.3]
import React, { forwardRef } from 'react';
import { useTranslation } from 'react-i18next';
import { cn } from '@/utils/cn';
import type { CustomField } from '../types';

export interface CustomFieldValueDisplayProps extends React.HTMLAttributes<HTMLDivElement> {
  field?: CustomField;
  value?: unknown;
}

const CustomFieldValueDisplay = forwardRef<HTMLDivElement, CustomFieldValueDisplayProps>(
  ({ className, field: _field, value: _value, ...props }, ref) => {
    const { t } = useTranslation('custom-fields');

    // TODO: Format display based on field.type
    return (
      <div ref={ref} className={cn('mdt-text-sm mdt-text-foreground', className)} aria-label={t('field_value_label', 'Field value')} {...props}>
        <span className="mdt-text-muted-foreground">--</span>
      </div>
    );
  },
);

CustomFieldValueDisplay.displayName = 'CustomFieldValueDisplay';

export { CustomFieldValueDisplay };
