// [traces-to: FE-INC-05.1]
import React, { forwardRef } from 'react';
import { useTranslation } from 'react-i18next';
import { cn } from '@/utils/cn';
import type { SLATarget } from '../types';

export interface SLATargetSummaryProps extends React.HTMLAttributes<HTMLDivElement> {
  targets?: SLATarget[];
  isLoading?: boolean;
}

const SLATargetSummary = forwardRef<HTMLDivElement, SLATargetSummaryProps>(
  ({ className, targets: _targets, isLoading: _isLoading, ...props }, ref) => {
    const { t } = useTranslation('sla');

    return (
      <div ref={ref} className={cn('mdt-rounded-lg mdt-border mdt-border-border mdt-bg-background mdt-p-4', className)} aria-label={t('sla_target_summary_label', 'SLA target summary')} {...props}>
        <p className="mdt-text-sm mdt-text-muted-foreground">{t('sla_target_summary_placeholder', 'SLA target summary')}</p>
      </div>
    );
  },
);

SLATargetSummary.displayName = 'SLATargetSummary';

export { SLATargetSummary };
