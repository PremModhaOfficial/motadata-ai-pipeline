// [traces-to: FE-INC-01.1]
import React, { forwardRef } from 'react';
import { useTranslation } from 'react-i18next';
import { cn } from '@/utils/cn';
import type { IncidentStatus } from '../types';

export interface StatusTransitionSelectProps extends React.HTMLAttributes<HTMLDivElement> {
  currentStatus?: IncidentStatus;
  allowedTransitions?: IncidentStatus[];
  onStatusChange?: (status: IncidentStatus) => void;
  disabled?: boolean;
}

const StatusTransitionSelect = forwardRef<HTMLDivElement, StatusTransitionSelectProps>(
  ({ className, currentStatus: _currentStatus, allowedTransitions: _allowedTransitions, onStatusChange: _onStatusChange, disabled: _disabled, ...props }, ref) => {
    const { t } = useTranslation('incidents');

    return (
      <div
        ref={ref}
        className={cn('mdt-w-full', className)}
        aria-label={t('status_select_label', 'Status transition')}
        {...props}
      >
        <div className="mdt-h-10 mdt-rounded-md mdt-border mdt-border-input mdt-bg-background mdt-px-3" />
      </div>
    );
  },
);

StatusTransitionSelect.displayName = 'StatusTransitionSelect';

export { StatusTransitionSelect };
