// [traces-to: FE-INC-04.2]
import React, { forwardRef } from 'react';
import { useTranslation } from 'react-i18next';
import { cn } from '@/utils/cn';
import { Skeleton } from '@/components/common/Skeleton';
import { EmptyState } from '@/components/common/EmptyState';
import { formatDate } from '@/utils/format';
import type { WorklogEntry } from '../types';

export interface WorklogPanelProps extends React.HTMLAttributes<HTMLDivElement> {
  entries?: WorklogEntry[];
  isLoading?: boolean;
  incidentId?: string;
  totalMinutes?: number;
}

function formatDuration(minutes: number): string {
  const hours = Math.floor(minutes / 60);
  const mins = minutes % 60;
  if (hours === 0) return `${mins}m`;
  if (mins === 0) return `${hours}h`;
  return `${hours}h ${mins}m`;
}

const WorklogPanel = forwardRef<HTMLDivElement, WorklogPanelProps>(
  ({ className, entries, isLoading, totalMinutes, ...props }, ref) => {
    const { t } = useTranslation('incidents');

    if (isLoading) {
      return (
        <div ref={ref} className={cn('mdt-space-y-3', className)} aria-busy="true" {...props}>
          {Array.from({ length: 3 }).map((_, i) => (
            <Skeleton key={i} className="mdt-h-16 mdt-w-full mdt-rounded-md" />
          ))}
        </div>
      );
    }

    const items = entries ?? [];
    const computedTotal = totalMinutes ?? items.reduce((sum, e) => sum + e.time_spent_minutes, 0);

    if (items.length === 0) {
      return (
        <div ref={ref} className={className} {...props}>
          <EmptyState
            title={t('collaboration.no_worklogs')}
            description={t('collaboration.no_worklogs_desc')}
          />
        </div>
      );
    }

    return (
      <div ref={ref} className={cn('mdt-space-y-4', className)} aria-label={t('collaboration.worklog_panel')} {...props}>
        <div className="mdt-flex mdt-items-center mdt-justify-between mdt-rounded-md mdt-bg-muted/50 mdt-px-4 mdt-py-2">
          <span className="mdt-text-sm mdt-font-medium mdt-text-foreground">
            {t('collaboration.total_time')}
          </span>
          <span className="mdt-text-sm mdt-font-bold mdt-text-foreground">
            {formatDuration(computedTotal)}
          </span>
        </div>
        <div className="mdt-space-y-3">
          {items.map((entry) => (
            <div
              key={entry.id}
              className="mdt-rounded-md mdt-border mdt-border-border mdt-p-3"
            >
              <div className="mdt-flex mdt-items-center mdt-justify-between mdt-gap-2">
                <span className="mdt-text-sm mdt-font-medium mdt-text-foreground">
                  {entry.performer_name}
                </span>
                <span className="mdt-rounded-full mdt-bg-blue-100 mdt-px-2 mdt-py-0.5 mdt-text-xs mdt-font-medium mdt-text-blue-800 dark:mdt-bg-blue-900 dark:mdt-text-blue-100">
                  {formatDuration(entry.time_spent_minutes)}
                </span>
              </div>
              <p className="mdt-mt-1 mdt-text-sm mdt-text-muted-foreground">
                {entry.description}
              </p>
              <time
                dateTime={entry.created_at}
                className="mdt-mt-1 mdt-block mdt-text-xs mdt-text-muted-foreground"
              >
                {formatDate(entry.created_at, { format: 'relative' })}
              </time>
            </div>
          ))}
        </div>
      </div>
    );
  },
);

WorklogPanel.displayName = 'WorklogPanel';

export { WorklogPanel };
