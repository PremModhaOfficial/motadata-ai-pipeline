// [traces-to: FE-FND-07.2]
import React, { forwardRef } from 'react';
import { useTranslation } from 'react-i18next';
import { cn } from '@/utils/cn';

export interface DateFormatSelectorProps extends React.HTMLAttributes<HTMLDivElement> {
  value?: string;
  onFormatChange?: (format: string) => void;
}

const DateFormatSelector = forwardRef<HTMLDivElement, DateFormatSelectorProps>(
  ({ className, value: _value, onFormatChange: _onFormatChange, ...props }, ref) => {
    const { t } = useTranslation('account');

    // TODO: Wire with Select + format list when implementing US-FND-07.2.02
    return (
      <div
        ref={ref}
        className={cn('mdt-w-full', className)}
        aria-label={t('date_format_selector_label', 'Date format selector')}
        {...props}
      >
        <div className="mdt-h-10 mdt-rounded-md mdt-border mdt-border-input mdt-bg-background mdt-px-3" />
      </div>
    );
  },
);

DateFormatSelector.displayName = 'DateFormatSelector';

export { DateFormatSelector };
