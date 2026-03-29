// [traces-to: FE-INC-05.0]
import React, { forwardRef } from 'react';
import { useTranslation } from 'react-i18next';
import { cn } from '@/utils/cn';
import type { Holiday } from '../types';

export interface HolidayCalendarProps extends React.HTMLAttributes<HTMLDivElement> {
  holidays?: Holiday[];
  onHolidaysChange?: (holidays: Holiday[]) => void;
  onAddHoliday?: () => void;
  onRemoveHoliday?: (index: number) => void;
}

const HolidayCalendar = forwardRef<HTMLDivElement, HolidayCalendarProps>(
  ({ className, holidays: _holidays, onHolidaysChange: _onHolidaysChange, onAddHoliday: _onAddHoliday, onRemoveHoliday: _onRemoveHoliday, ...props }, ref) => {
    const { t } = useTranslation('sla');

    return (
      <div ref={ref} className={cn('mdt-space-y-3', className)} aria-label={t('holiday_calendar_label', 'Holiday calendar')} {...props}>
        <p className="mdt-text-sm mdt-text-muted-foreground">{t('holiday_placeholder', 'Holiday calendar')}</p>
      </div>
    );
  },
);

HolidayCalendar.displayName = 'HolidayCalendar';

export { HolidayCalendar };
