// [traces-to: FE-INC-05.2]
import React, { forwardRef } from 'react';
import { useTranslation } from 'react-i18next';
import { cn } from '@/utils/cn';
import type { SLATimer } from '../types';

export interface SLATimerDisplayProps extends React.HTMLAttributes<HTMLDivElement> {
  timer?: SLATimer;
  showResponse?: boolean;
  showResolution?: boolean;
}

const SLATimerDisplay = forwardRef<HTMLDivElement, SLATimerDisplayProps>(
  ({ className, timer: _timer, showResponse: _showResponse, showResolution: _showResolution, ...props }, ref) => {
    const { t } = useTranslation('sla');

    return (
      <div ref={ref} className={cn('mdt-flex mdt-items-center mdt-gap-4', className)} role="timer" aria-label={t('sla_timer_label', 'SLA timer')} {...props}>
        <span className="mdt-text-sm mdt-text-muted-foreground">{t('sla_timer_placeholder', 'SLA timer display')}</span>
      </div>
    );
  },
);

SLATimerDisplay.displayName = 'SLATimerDisplay';

export { SLATimerDisplay };
