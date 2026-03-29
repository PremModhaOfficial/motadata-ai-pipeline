// [traces-to: FE-INC-01.1]
import React, { forwardRef } from 'react';
import { useTranslation } from 'react-i18next';
import { cn } from '@/utils/cn';
import type { AssigneeOption } from '../types';

export interface AssigneeSelectProps extends React.HTMLAttributes<HTMLDivElement> {
  value?: string;
  options?: AssigneeOption[];
  onAssigneeChange?: (assigneeId: string | undefined) => void;
  disabled?: boolean;
}

const AssigneeSelect = forwardRef<HTMLDivElement, AssigneeSelectProps>(
  ({ className, value: _value, options: _options, onAssigneeChange: _onAssigneeChange, disabled: _disabled, ...props }, ref) => {
    const { t } = useTranslation('incidents');

    return (
      <div ref={ref} className={cn('mdt-w-full', className)} aria-label={t('assignee_select_label', 'Select assignee')} {...props}>
        <div className="mdt-h-10 mdt-rounded-md mdt-border mdt-border-input mdt-bg-background mdt-px-3" />
      </div>
    );
  },
);

AssigneeSelect.displayName = 'AssigneeSelect';

export { AssigneeSelect };
