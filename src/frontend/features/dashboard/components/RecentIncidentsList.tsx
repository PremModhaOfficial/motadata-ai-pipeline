// [traces-to: FE-DASH-01]
import React, { forwardRef, useCallback } from 'react';
import { useNavigate } from 'react-router-dom';
import { useTranslation } from 'react-i18next';
import { cn } from '@/utils/cn';
import { Skeleton } from '@/components/common/Skeleton';
import { StatusBadge } from '@/components/common/StatusBadge';
import { EmptyState } from '@/components/common/EmptyState';
import { formatDate } from '@/utils/format';
import type { RecentIncident } from '../types';

const STATUS_VARIANT_MAP: Record<string, 'error' | 'warning' | 'pending' | 'active' | 'inactive'> = {
  open: 'error', in_progress: 'warning', pending: 'pending', resolved: 'active', closed: 'inactive',
};

export interface RecentIncidentsListProps extends React.HTMLAttributes<HTMLDivElement> {
  incidents?: RecentIncident[];
  isLoading?: boolean;
}

const RecentIncidentsList = forwardRef<HTMLDivElement, RecentIncidentsListProps>(
  ({ className, incidents, isLoading, ...props }, ref) => {
    const { t } = useTranslation('dashboard');
    const navigate = useNavigate();

    const handleRowClick = useCallback((id: string) => {
      navigate(`/incidents/${id}`);
    }, [navigate]);

    if (isLoading) {
      return (
        <div ref={ref} className={cn('mdt-rounded-lg mdt-border mdt-border-border mdt-p-5', className)} aria-busy="true" {...props}>
          <Skeleton className="mdt-h-6 mdt-w-48 mdt-mb-4" />
          <div className="mdt-space-y-3">
            {Array.from({ length: 5 }).map((_, i) => (
              <Skeleton key={i} className="mdt-h-10 mdt-w-full" />
            ))}
          </div>
        </div>
      );
    }

    const items = incidents ?? [];

    return (
      <div ref={ref} className={cn('mdt-rounded-lg mdt-border mdt-border-border mdt-p-5', className)} {...props}>
        <h3 className="mdt-text-sm mdt-font-semibold mdt-text-foreground mdt-mb-4">
          {t('recent.title')}
        </h3>
        {items.length === 0 ? (
          <EmptyState title={t('recent.empty')} description={t('recent.empty_desc')} />
        ) : (
          <div className="mdt-overflow-x-auto">
            <table className="mdt-w-full mdt-text-sm">
              <thead>
                <tr className="mdt-border-b mdt-border-border mdt-bg-muted/50">
                  <th className="mdt-px-3 mdt-py-2 mdt-text-left mdt-font-medium">{t('recent.col_title')}</th>
                  <th className="mdt-px-3 mdt-py-2 mdt-text-left mdt-font-medium">{t('recent.col_status')}</th>
                  <th className="mdt-px-3 mdt-py-2 mdt-text-left mdt-font-medium">{t('recent.col_assignee')}</th>
                  <th className="mdt-px-3 mdt-py-2 mdt-text-left mdt-font-medium">{t('recent.col_created')}</th>
                </tr>
              </thead>
              <tbody>
                {items.map((incident) => (
                  <tr
                    key={incident.id}
                    onClick={() => handleRowClick(incident.id)}
                    onKeyDown={(e) => { if (e.key === 'Enter') handleRowClick(incident.id); }}
                    tabIndex={0}
                    role="link"
                    className="mdt-cursor-pointer mdt-border-b mdt-border-border last:mdt-border-0 hover:mdt-bg-muted/30"
                  >
                    <td className="mdt-px-3 mdt-py-2 mdt-font-medium mdt-text-foreground">{incident.title}</td>
                    <td className="mdt-px-3 mdt-py-2">
                      <StatusBadge
                        label={t(`status.${incident.status}`)}
                        variant={STATUS_VARIANT_MAP[incident.status] ?? 'info'}
                      />
                    </td>
                    <td className="mdt-px-3 mdt-py-2 mdt-text-muted-foreground">
                      {incident.assignee_name ?? t('recent.unassigned')}
                    </td>
                    <td className="mdt-px-3 mdt-py-2 mdt-text-muted-foreground">
                      {formatDate(incident.created_at, { format: 'relative' })}
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        )}
      </div>
    );
  },
);

RecentIncidentsList.displayName = 'RecentIncidentsList';

export { RecentIncidentsList };
