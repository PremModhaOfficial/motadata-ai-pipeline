// [traces-to: FE-INC-03.2]
import React, { forwardRef } from 'react';
import { useTranslation } from 'react-i18next';
import { cn } from '@/utils/cn';
import type { MandatoryRule } from '../types';

export interface MandatoryRuleConfigProps extends React.HTMLAttributes<HTMLDivElement> {
  rules?: MandatoryRule[];
  onRulesChange?: (rules: MandatoryRule[]) => void;
}

const MandatoryRuleConfig = forwardRef<HTMLDivElement, MandatoryRuleConfigProps>(
  ({ className, rules: _rules, onRulesChange: _onRulesChange, ...props }, ref) => {
    const { t } = useTranslation('custom-fields');

    return (
      <div ref={ref} className={cn('mdt-space-y-3', className)} aria-label={t('mandatory_rule_label', 'Mandatory rules')} {...props}>
        <p className="mdt-text-sm mdt-text-muted-foreground">{t('mandatory_rule_placeholder', 'Mandatory rule configuration')}</p>
      </div>
    );
  },
);

MandatoryRuleConfig.displayName = 'MandatoryRuleConfig';

export { MandatoryRuleConfig };
