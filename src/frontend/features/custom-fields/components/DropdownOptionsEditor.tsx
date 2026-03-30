// [traces-to: FE-INC-03.1]
import React, { forwardRef } from 'react';
import { useTranslation } from 'react-i18next';
import { cn } from '@/utils/cn';
import type { DropdownOption } from '../types';

export interface DropdownOptionsEditorProps extends React.HTMLAttributes<HTMLDivElement> {
  options?: DropdownOption[];
  onOptionsChange?: (options: DropdownOption[]) => void;
  maxOptions?: number;
}

const DropdownOptionsEditor = forwardRef<HTMLDivElement, DropdownOptionsEditorProps>(
  ({ className, options: _options, onOptionsChange: _onOptionsChange, maxOptions: _maxOptions, ...props }, ref) => {
    const { t } = useTranslation('custom-fields');

    return (
      <div ref={ref} className={cn('mdt-space-y-2', className)} aria-label={t('dropdown_options_label', 'Dropdown options')} {...props}>
        <p className="mdt-text-sm mdt-text-muted-foreground">{t('dropdown_options_placeholder', 'Dropdown options editor')}</p>
      </div>
    );
  },
);

DropdownOptionsEditor.displayName = 'DropdownOptionsEditor';

export { DropdownOptionsEditor };
