// [traces-to: FE-INC-05.3]
import React, { forwardRef } from 'react';
import { useTranslation } from 'react-i18next';
import { cn } from '@/utils/cn';
import type { EscalationAction } from '../types';

export interface EscalationActionConfigProps extends React.HTMLAttributes<HTMLDivElement> {
  action?: EscalationAction;
  onActionChange?: (action: EscalationAction) => void;
  disabled?: boolean;
}

const EscalationActionConfig = forwardRef<HTMLDivElement, EscalationActionConfigProps>(
  ({ className, action: _action, onActionChange: _onActionChange, disabled: _disabled, ...props }, ref) => {
    const { t } = useTranslation('sla');

    return (
      <div ref={ref} className={cn('mdt-flex mdt-items-center mdt-gap-3', className)} role="radiogroup" aria-label={t('escalation_action_label', 'Escalation action')} {...props}>
        <span className="mdt-text-sm mdt-text-muted-foreground">{t('escalation_action_placeholder', 'Escalation action config')}</span>
      </div>
    );
  },
);

EscalationActionConfig.displayName = 'EscalationActionConfig';

export { EscalationActionConfig };
