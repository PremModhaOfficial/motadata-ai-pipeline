// [traces-to: FE-INC-05.0]
import React, { forwardRef } from 'react';
import { useTranslation } from 'react-i18next';
import { cn } from '@/utils/cn';
import type { BusinessHours } from '../types';

export interface BusinessHoursFormProps extends React.HTMLAttributes<HTMLFormElement> {
  businessHours?: BusinessHours;
  onSubmit?: (e: React.FormEvent<HTMLFormElement>) => void;
  isSubmitting?: boolean;
  mode?: 'create' | 'edit';
}

const BusinessHoursForm = forwardRef<HTMLFormElement, BusinessHoursFormProps>(
  ({ className, businessHours: _businessHours, onSubmit, isSubmitting: _isSubmitting, mode: _mode, ...props }, ref) => {
    const { t } = useTranslation('sla');

    return (
      <form ref={ref} className={cn('mdt-space-y-6', className)} onSubmit={onSubmit} aria-label={t('business_hours_form_label', 'Business hours form')} noValidate {...props}>
        <p className="mdt-text-sm mdt-text-muted-foreground">{t('business_hours_form_placeholder', 'Business hours form')}</p>
      </form>
    );
  },
);

BusinessHoursForm.displayName = 'BusinessHoursForm';

export { BusinessHoursForm };
