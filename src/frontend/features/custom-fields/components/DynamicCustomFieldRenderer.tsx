// [traces-to: FE-INC-03.3]
import React, { forwardRef } from 'react';
import { useTranslation } from 'react-i18next';
import { cn } from '@/utils/cn';
import type { CustomField } from '../types';

export interface DynamicCustomFieldRendererProps extends React.HTMLAttributes<HTMLDivElement> {
  field?: CustomField;
  value?: unknown;
  onChange?: (value: unknown) => void;
  error?: string;
  disabled?: boolean;
}

const DynamicCustomFieldRenderer = forwardRef<HTMLDivElement, DynamicCustomFieldRendererProps>(
  ({ className, field: _field, value: _value, onChange: _onChange, error: _error, disabled: _disabled, ...props }, ref) => {
    const { t } = useTranslation('custom-fields');

    // TODO: Switch on field.type to render appropriate input (text, number, dropdown, etc.)
    return (
      <div ref={ref} className={cn('mdt-w-full', className)} aria-label={t('dynamic_field_label', 'Custom field')} {...props}>
        <div className="mdt-h-10 mdt-rounded-md mdt-border mdt-border-input mdt-bg-background mdt-px-3" />
      </div>
    );
  },
);

DynamicCustomFieldRenderer.displayName = 'DynamicCustomFieldRenderer';

export { DynamicCustomFieldRenderer };
