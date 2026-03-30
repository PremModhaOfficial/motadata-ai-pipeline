// [traces-to: FE-INC-04.2]
import React, { forwardRef } from 'react';
import { useTranslation } from 'react-i18next';
import { cn } from '@/utils/cn';
import type { WorklogEntry } from '../types';

export interface WorklogPanelProps extends React.HTMLAttributes<HTMLDivElement> {
  entries?: WorklogEntry[];
  isLoading?: boolean;
  incidentId?: string;
  totalMinutes?: number;
}

const WorklogPanel = forwardRef<HTMLDivElement, WorklogPanelProps>(
  ({ className, entries: _entries, isLoading: _isLoading, incidentId: _incidentId, totalMinutes: _totalMinutes, ...props }, ref) => {
    const { t } = useTranslation('incidents');

    return (
      <div ref={ref} className={cn('mdt-space-y-4', className)} aria-label={t('worklog_panel_label', 'Work log')} {...props}>
        <p className="mdt-text-sm mdt-text-muted-foreground">{t('worklog_placeholder', 'Worklog panel')}</p>
      </div>
    );
  },
);

WorklogPanel.displayName = 'WorklogPanel';

export { WorklogPanel };
