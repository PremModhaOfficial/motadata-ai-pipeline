// [traces-to: FE-DASH-01]
import React, { forwardRef } from 'react';
import { useTranslation } from 'react-i18next';
import { cn } from '@/utils/cn';
import { Skeleton } from '@/components/common/Skeleton';
import { formatNumber } from '@/utils/format';
import type { DashboardStats } from '../types';

export interface IncidentStatsCardProps extends React.HTMLAttributes<HTMLDivElement> {
  stats?: DashboardStats;
  isLoading?: boolean;
}

interface SingleStatProps {
  label: string;
  value: number;
  colorClass: string;
}

function SingleStat({ label, value, colorClass }: SingleStatProps) {
  return (
    <div className={cn('mdt-rounded-lg mdt-border mdt-border-border mdt-p-5', colorClass)}>
      <p className="mdt-text-sm mdt-font-medium mdt-opacity-80">{label}</p>
      <p className="mdt-mt-1 mdt-text-3xl mdt-font-bold">{formatNumber(value)}</p>
    </div>
  );
}

const IncidentStatsCard = forwardRef<HTMLDivElement, IncidentStatsCardProps>(
  ({ className, stats, isLoading, ...props }, ref) => {
    const { t } = useTranslation('dashboard');

    if (isLoading) {
      return (
        <div ref={ref} className={cn('mdt-grid mdt-grid-cols-2 mdt-gap-4 lg:mdt-grid-cols-4', className)} aria-busy="true" {...props}>
          {Array.from({ length: 4 }).map((_, i) => (
            <Skeleton key={i} className="mdt-h-24 mdt-w-full mdt-rounded-lg" />
          ))}
        </div>
      );
    }

    const s = stats ?? { total_incidents: 0, open_incidents: 0, in_progress_incidents: 0, resolved_incidents: 0, closed_incidents: 0, overdue_incidents: 0 };

    return (
      <div ref={ref} className={cn('mdt-grid mdt-grid-cols-2 mdt-gap-4 lg:mdt-grid-cols-4', className)} {...props}>
        <SingleStat
          label={t('stats.open')}
          value={s.open_incidents}
          colorClass="mdt-bg-red-50 mdt-text-red-700 dark:mdt-bg-red-950 dark:mdt-text-red-300"
        />
        <SingleStat
          label={t('stats.in_progress')}
          value={s.in_progress_incidents}
          colorClass="mdt-bg-yellow-50 mdt-text-yellow-700 dark:mdt-bg-yellow-950 dark:mdt-text-yellow-300"
        />
        <SingleStat
          label={t('stats.resolved')}
          value={s.resolved_incidents}
          colorClass="mdt-bg-green-50 mdt-text-green-700 dark:mdt-bg-green-950 dark:mdt-text-green-300"
        />
        <SingleStat
          label={t('stats.overdue')}
          value={s.overdue_incidents}
          colorClass="mdt-bg-orange-50 mdt-text-orange-700 dark:mdt-bg-orange-950 dark:mdt-text-orange-300"
        />
      </div>
    );
  },
);

IncidentStatsCard.displayName = 'IncidentStatsCard';

export { IncidentStatsCard };
