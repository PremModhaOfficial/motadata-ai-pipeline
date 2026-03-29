// [traces-to: FE-INC-05.0]
import React, { forwardRef } from 'react';
import { useTranslation } from 'react-i18next';
import { cn } from '@/utils/cn';
import type { WorkingDay } from '../types';

export interface WorkingDayScheduleProps extends React.HTMLAttributes<HTMLDivElement> {
  days?: WorkingDay[];
  onDaysChange?: (days: WorkingDay[]) => void;
  disabled?: boolean;
}

const WorkingDaySchedule = forwardRef<HTMLDivElement, WorkingDayScheduleProps>(
  ({ className, days: _days, onDaysChange: _onDaysChange, disabled: _disabled, ...props }, ref) => {
    const { t } = useTranslation('sla');

    return (
      <div ref={ref} className={cn('mdt-space-y-2', className)} role="group" aria-label={t('working_day_label', 'Working day schedule')} {...props}>
        <p className="mdt-text-sm mdt-text-muted-foreground">{t('working_day_placeholder', 'Working day schedule')}</p>
      </div>
    );
  },
);

WorkingDaySchedule.displayName = 'WorkingDaySchedule';

export { WorkingDaySchedule };
