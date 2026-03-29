// [traces-to: FE-INC-01.1]
import React, { forwardRef } from 'react';
import { useTranslation } from 'react-i18next';
import { cn } from '@/utils/cn';
import type { GroupOption } from '../types';

export interface GroupSelectProps extends React.HTMLAttributes<HTMLDivElement> {
  value?: string;
  options?: GroupOption[];
  onGroupChange?: (groupId: string | undefined) => void;
  disabled?: boolean;
}

const GroupSelect = forwardRef<HTMLDivElement, GroupSelectProps>(
  ({ className, value: _value, options: _options, onGroupChange: _onGroupChange, disabled: _disabled, ...props }, ref) => {
    const { t } = useTranslation('incidents');

    return (
      <div ref={ref} className={cn('mdt-w-full', className)} aria-label={t('group_select_label', 'Select group')} {...props}>
        <div className="mdt-h-10 mdt-rounded-md mdt-border mdt-border-input mdt-bg-background mdt-px-3" />
      </div>
    );
  },
);

GroupSelect.displayName = 'GroupSelect';

export { GroupSelect };
