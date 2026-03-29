// [traces-to: FE-FND-07.1]
import React, { forwardRef } from 'react';
import { useTranslation } from 'react-i18next';
import { cn } from '@/utils/cn';

export interface ColorPickerProps extends React.HTMLAttributes<HTMLDivElement> {
  value?: string;
  onColorChange?: (color: string) => void;
  label?: string;
}

const ColorPicker = forwardRef<HTMLDivElement, ColorPickerProps>(
  ({ className, value: _value, onColorChange: _onColorChange, label: _label, ...props }, ref) => {
    const { t } = useTranslation('account');

    // TODO: Wire native color input + hex display when implementing US-FND-07.1.03
    return (
      <div
        ref={ref}
        className={cn('mdt-flex mdt-items-center mdt-gap-3', className)}
        role="group"
        aria-label={t('color_picker_label', 'Color picker')}
        {...props}
      >
        <div className="mdt-h-8 mdt-w-8 mdt-rounded-md mdt-border mdt-border-border mdt-bg-primary" />
        <span className="mdt-text-sm mdt-text-muted-foreground">#000000</span>
      </div>
    );
  },
);

ColorPicker.displayName = 'ColorPicker';

export { ColorPicker };
