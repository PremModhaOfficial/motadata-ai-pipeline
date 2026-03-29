// [traces-to: FE-INC-05.1]
import React, { forwardRef } from 'react';
import { useTranslation } from 'react-i18next';
import { cn } from '@/utils/cn';
import type { SLATarget } from '../types';

export interface SLATargetFormProps extends React.HTMLAttributes<HTMLFormElement> {
  target?: SLATarget;
  onSubmit?: (e: React.FormEvent<HTMLFormElement>) => void;
  isSubmitting?: boolean;
  mode?: 'create' | 'edit';
}

const SLATargetForm = forwardRef<HTMLFormElement, SLATargetFormProps>(
  ({ className, target: _target, onSubmit, isSubmitting: _isSubmitting, mode: _mode, ...props }, ref) => {
    const { t } = useTranslation('sla');

    return (
      <form ref={ref} className={cn('mdt-space-y-6', className)} onSubmit={onSubmit} aria-label={t('sla_target_form_label', 'SLA target form')} noValidate {...props}>
        <p className="mdt-text-sm mdt-text-muted-foreground">{t('sla_target_form_placeholder', 'SLA target form')}</p>
      </form>
    );
  },
);

SLATargetForm.displayName = 'SLATargetForm';

export { SLATargetForm };
