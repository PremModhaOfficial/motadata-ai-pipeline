// [traces-to: FE-FND-07.2]
import React, { forwardRef } from 'react';
import { useTranslation } from 'react-i18next';
import { cn } from '@/utils/cn';

export interface TimezoneSelectorProps extends React.HTMLAttributes<HTMLDivElement> {
  value?: string;
  onTimezoneChange?: (timezone: string) => void;
}

const TimezoneSelector = forwardRef<HTMLDivElement, TimezoneSelectorProps>(
  ({ className, value: _value, onTimezoneChange: _onTimezoneChange, ...props }, ref) => {
    const { t } = useTranslation('account');

    // TODO: Wire with Combobox + timezone list when implementing US-FND-07.2.01
    return (
      <div
        ref={ref}
        className={cn('mdt-w-full', className)}
        aria-label={t('timezone_selector_label', 'Timezone selector')}
        {...props}
      >
        <div className="mdt-h-10 mdt-rounded-md mdt-border mdt-border-input mdt-bg-background mdt-px-3" />
      </div>
    );
  },
);

TimezoneSelector.displayName = 'TimezoneSelector';

export { TimezoneSelector };
