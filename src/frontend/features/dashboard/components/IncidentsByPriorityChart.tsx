// [traces-to: FE-DASH-01]
import React, { forwardRef } from 'react';
import { useTranslation } from 'react-i18next';
import { cn } from '@/utils/cn';
import { Skeleton } from '@/components/common/Skeleton';
import type { IncidentsByPriorityItem } from '../types';

export interface IncidentsByPriorityChartProps extends React.HTMLAttributes<HTMLDivElement> {
  data?: IncidentsByPriorityItem[];
  isLoading?: boolean;
}

const PRIORITY_COLORS: Record<string, string> = {
  critical: 'mdt-bg-red-500',
  high: 'mdt-bg-orange-500',
  medium: 'mdt-bg-blue-500',
  low: 'mdt-bg-gray-400',
};

const IncidentsByPriorityChart = forwardRef<HTMLDivElement, IncidentsByPriorityChartProps>(
  ({ className, data, isLoading, ...props }, ref) => {
    const { t } = useTranslation('dashboard');

    if (isLoading) {
      return (
        <div ref={ref} className={cn('mdt-rounded-lg mdt-border mdt-border-border mdt-p-5', className)} aria-busy="true" {...props}>
          <Skeleton className="mdt-h-6 mdt-w-48 mdt-mb-4" />
          <Skeleton className="mdt-h-40 mdt-w-full" />
        </div>
      );
    }

    const items = data ?? [];
    const maxCount = Math.max(...items.map((d) => d.count), 1);

    return (
      <div ref={ref} className={cn('mdt-rounded-lg mdt-border mdt-border-border mdt-p-5', className)} {...props}>
        <h3 className="mdt-text-sm mdt-font-semibold mdt-text-foreground mdt-mb-4">
          {t('charts.by_priority')}
        </h3>
        <div className="mdt-space-y-3" role="img" aria-label={t('charts.by_priority')}>
          {items.map((item) => (
            <div key={item.priority} className="mdt-flex mdt-items-center mdt-gap-3">
              <span className="mdt-w-16 mdt-text-xs mdt-font-medium mdt-text-muted-foreground mdt-text-right">
                {t(`priority.${item.priority}`)}
              </span>
              <div className="mdt-flex-1 mdt-h-6 mdt-rounded mdt-bg-muted">
                <div
                  className={cn('mdt-h-6 mdt-rounded mdt-transition-all mdt-flex mdt-items-center mdt-justify-end mdt-px-2', PRIORITY_COLORS[item.priority])}
                  style={{ width: `${Math.max((item.count / maxCount) * 100, 8)}%` }}
                >
                  <span className="mdt-text-xs mdt-font-bold mdt-text-white">{item.count}</span>
                </div>
              </div>
            </div>
          ))}
        </div>
      </div>
    );
  },
);

IncidentsByPriorityChart.displayName = 'IncidentsByPriorityChart';

export { IncidentsByPriorityChart };
