// [traces-to: FE-DASH-01]
import React, { forwardRef } from 'react';
import { useTranslation } from 'react-i18next';
import { cn } from '@/utils/cn';
import { Skeleton } from '@/components/common/Skeleton';
import type { IncidentsByStatusItem } from '../types';

export interface IncidentsByStatusChartProps extends React.HTMLAttributes<HTMLDivElement> {
  data?: IncidentsByStatusItem[];
  isLoading?: boolean;
}

const DEFAULT_COLOR = { bg: 'mdt-bg-gray-100 dark:mdt-bg-gray-800', text: 'mdt-text-gray-600 dark:mdt-text-gray-400' };

const STATUS_COLORS: Record<string, { bg: string; text: string }> = {
  open: { bg: 'mdt-bg-red-100 dark:mdt-bg-red-900', text: 'mdt-text-red-800 dark:mdt-text-red-100' },
  in_progress: { bg: 'mdt-bg-yellow-100 dark:mdt-bg-yellow-900', text: 'mdt-text-yellow-800 dark:mdt-text-yellow-100' },
  pending: { bg: 'mdt-bg-orange-100 dark:mdt-bg-orange-900', text: 'mdt-text-orange-800 dark:mdt-text-orange-100' },
  resolved: { bg: 'mdt-bg-green-100 dark:mdt-bg-green-900', text: 'mdt-text-green-800 dark:mdt-text-green-100' },
  closed: { bg: 'mdt-bg-gray-100 dark:mdt-bg-gray-800', text: 'mdt-text-gray-600 dark:mdt-text-gray-400' },
};

const IncidentsByStatusChart = forwardRef<HTMLDivElement, IncidentsByStatusChartProps>(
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
    const total = items.reduce((sum, d) => sum + d.count, 0);

    return (
      <div ref={ref} className={cn('mdt-rounded-lg mdt-border mdt-border-border mdt-p-5', className)} {...props}>
        <h3 className="mdt-text-sm mdt-font-semibold mdt-text-foreground mdt-mb-4">
          {t('charts.by_status')}
        </h3>
        <div className="mdt-space-y-3" role="img" aria-label={t('charts.by_status')}>
          {items.map((item) => {
            const colors = STATUS_COLORS[item.status] ?? DEFAULT_COLOR;
            const pct = total > 0 ? Math.round((item.count / total) * 100) : 0;
            return (
              <div
                key={item.status}
                className={cn('mdt-flex mdt-items-center mdt-justify-between mdt-rounded-md mdt-px-3 mdt-py-2', colors.bg)}
              >
                <span className={cn('mdt-text-sm mdt-font-medium', colors.text)}>
                  {t(`status.${item.status}`)}
                </span>
                <div className="mdt-flex mdt-items-center mdt-gap-2">
                  <span className={cn('mdt-text-lg mdt-font-bold', colors.text)}>{item.count}</span>
                  <span className={cn('mdt-text-xs', colors.text)}>({pct}%)</span>
                </div>
              </div>
            );
          })}
        </div>
        {total > 0 && (
          <p className="mdt-mt-3 mdt-text-xs mdt-text-muted-foreground mdt-text-right">
            {t('charts.total')}: {total}
          </p>
        )}
      </div>
    );
  },
);

IncidentsByStatusChart.displayName = 'IncidentsByStatusChart';

export { IncidentsByStatusChart };
