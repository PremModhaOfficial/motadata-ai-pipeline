// [traces-to: FE-INC-03.1]
import React, { forwardRef } from 'react';
import { useTranslation } from 'react-i18next';
import { cn } from '@/utils/cn';
import type { CustomField } from '../types';

export interface CustomFieldFormProps extends React.HTMLAttributes<HTMLFormElement> {
  field?: CustomField;
  onSubmit?: (e: React.FormEvent<HTMLFormElement>) => void;
  isSubmitting?: boolean;
  mode?: 'create' | 'edit';
}

const CustomFieldForm = forwardRef<HTMLFormElement, CustomFieldFormProps>(
  ({ className, field: _field, onSubmit, isSubmitting: _isSubmitting, mode: _mode, ...props }, ref) => {
    const { t } = useTranslation('custom-fields');

    return (
      <form ref={ref} className={cn('mdt-space-y-6', className)} onSubmit={onSubmit} aria-label={t('field_form_label', 'Custom field form')} noValidate {...props}>
        <p className="mdt-text-sm mdt-text-muted-foreground">{t('form_placeholder', 'Custom field form')}</p>
      </form>
    );
  },
);

CustomFieldForm.displayName = 'CustomFieldForm';

export { CustomFieldForm };
