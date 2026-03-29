// [traces-to: FE-INC-05.3]
import React, { forwardRef } from 'react';
import { useTranslation } from 'react-i18next';
import { cn } from '@/utils/cn';
import type { EscalationRule } from '../types';

export interface EscalationRuleFormProps extends React.HTMLAttributes<HTMLFormElement> {
  rule?: EscalationRule;
  onSubmit?: (e: React.FormEvent<HTMLFormElement>) => void;
  isSubmitting?: boolean;
  mode?: 'create' | 'edit';
}

const EscalationRuleForm = forwardRef<HTMLFormElement, EscalationRuleFormProps>(
  ({ className, rule: _rule, onSubmit, isSubmitting: _isSubmitting, mode: _mode, ...props }, ref) => {
    const { t } = useTranslation('sla');

    return (
      <form ref={ref} className={cn('mdt-space-y-6', className)} onSubmit={onSubmit} aria-label={t('escalation_form_label', 'Escalation rule form')} noValidate {...props}>
        <p className="mdt-text-sm mdt-text-muted-foreground">{t('escalation_form_placeholder', 'Escalation rule form')}</p>
      </form>
    );
  },
);

EscalationRuleForm.displayName = 'EscalationRuleForm';

export { EscalationRuleForm };
