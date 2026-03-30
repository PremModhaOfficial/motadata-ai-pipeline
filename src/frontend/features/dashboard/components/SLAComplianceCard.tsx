// [traces-to: FE-DASH-01]
import React, { forwardRef } from 'react';
import { useTranslation } from 'react-i18next';
import { cn } from '@/utils/cn';
import { Skeleton } from '@/components/common/Skeleton';
import type { SLAComplianceStats } from '../types';

export interface SLAComplianceCardProps extends React.HTMLAttributes<HTMLDivElement> {
  stats?: SLAComplianceStats;
  isLoading?: boolean;
}

function ProgressBar({ value, max, colorClass }: { value: number; max: number; colorClass: string }) {
  const pct = max > 0 ? Math.round((value / max) * 100) : 0;
  return (
    <div className="mdt-flex mdt-items-center mdt-gap-3">
      <div className="mdt-flex-1 mdt-h-2 mdt-rounded-full mdt-bg-muted">
        <div
          className={cn('mdt-h-2 mdt-rounded-full mdt-transition-all', colorClass)}
          style={{ width: `${pct}%` }}
          role="progressbar"
          aria-valuenow={pct}
          aria-valuemin={0}
          aria-valuemax={100}
        />
      </div>
      <span className="mdt-text-sm mdt-font-medium mdt-text-foreground mdt-w-12 mdt-text-right">
        {pct}%
      </span>
    </div>
  );
}

const SLAComplianceCard = forwardRef<HTMLDivElement, SLAComplianceCardProps>(
  ({ className, stats, isLoading, ...props }, ref) => {
    const { t } = useTranslation('dashboard');

    if (isLoading) {
      return (
        <div ref={ref} className={cn('mdt-rounded-lg mdt-border mdt-border-border mdt-p-5', className)} aria-busy="true" {...props}>
          <Skeleton className="mdt-h-6 mdt-w-40 mdt-mb-4" />
          <div className="mdt-space-y-3">
            <Skeleton className="mdt-h-4 mdt-w-full" />
            <Skeleton className="mdt-h-4 mdt-w-full" />
          </div>
        </div>
      );
    }

    const s = stats ?? { total_sla_policies: 0, response_met: 0, response_breached: 0, resolution_met: 0, resolution_breached: 0, compliance_percentage: 0 };
    const responseTotal = s.response_met + s.response_breached;
    const resolutionTotal = s.resolution_met + s.resolution_breached;

    return (
      <div ref={ref} className={cn('mdt-rounded-lg mdt-border mdt-border-border mdt-p-5', className)} {...props}>
        <div className="mdt-flex mdt-items-center mdt-justify-between mdt-mb-4">
          <h3 className="mdt-text-sm mdt-font-semibold mdt-text-foreground">{t('sla.title')}</h3>
          <span className={cn(
            'mdt-rounded-full mdt-px-2.5 mdt-py-0.5 mdt-text-xs mdt-font-bold',
            s.compliance_percentage >= 90
              ? 'mdt-bg-green-100 mdt-text-green-800 dark:mdt-bg-green-900 dark:mdt-text-green-100'
              : s.compliance_percentage >= 70
                ? 'mdt-bg-yellow-100 mdt-text-yellow-800 dark:mdt-bg-yellow-900 dark:mdt-text-yellow-100'
                : 'mdt-bg-red-100 mdt-text-red-800 dark:mdt-bg-red-900 dark:mdt-text-red-100',
          )}>
            {s.compliance_percentage}%
          </span>
        </div>
        <div className="mdt-space-y-4">
          <div>
            <p className="mdt-mb-1 mdt-text-xs mdt-text-muted-foreground">
              {t('sla.response_sla')} ({s.response_met}/{responseTotal})
            </p>
            <ProgressBar value={s.response_met} max={responseTotal} colorClass="mdt-bg-green-500" />
          </div>
          <div>
            <p className="mdt-mb-1 mdt-text-xs mdt-text-muted-foreground">
              {t('sla.resolution_sla')} ({s.resolution_met}/{resolutionTotal})
            </p>
            <ProgressBar value={s.resolution_met} max={resolutionTotal} colorClass="mdt-bg-blue-500" />
          </div>
        </div>
      </div>
    );
  },
);

SLAComplianceCard.displayName = 'SLAComplianceCard';

export { SLAComplianceCard };
