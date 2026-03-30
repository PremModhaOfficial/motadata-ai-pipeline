// [traces-to: dashboard]
import React, { useMemo } from 'react';
import { useNavigate } from 'react-router-dom';
import { useTranslation } from 'react-i18next';
import { useIncidents } from '@/features/incidents/services/incidents-api';
import type { Incident, IncidentStatus } from '@/features/incidents/types';
import { PageHeader } from '@/components/common/PageHeader';
import { StatusBadge } from '@/components/common/StatusBadge';
import { Skeleton } from '@/components/common/Skeleton';
import { cn } from '@/utils/cn';
import { formatDate } from '@/utils/format';

const STATUS_VARIANT_MAP: Record<IncidentStatus, 'error' | 'warning' | 'pending' | 'active' | 'inactive'> = {
  open: 'error', in_progress: 'warning', pending: 'pending', resolved: 'active', closed: 'inactive',
};

interface StatCardProps { label: string; value: number; variant: string }

function StatCard({ label, value, variant }: StatCardProps) {
  const colorMap: Record<string, string> = {
    total: 'mdt-bg-blue-50 mdt-text-blue-700 dark:mdt-bg-blue-950 dark:mdt-text-blue-300',
    open: 'mdt-bg-red-50 mdt-text-red-700 dark:mdt-bg-red-950 dark:mdt-text-red-300',
    in_progress: 'mdt-bg-yellow-50 mdt-text-yellow-700 dark:mdt-bg-yellow-950 dark:mdt-text-yellow-300',
    resolved: 'mdt-bg-green-50 mdt-text-green-700 dark:mdt-bg-green-950 dark:mdt-text-green-300',
  };
  return (
    <div className={cn('mdt-rounded-lg mdt-border mdt-border-border mdt-p-5', colorMap[variant] ?? colorMap.total)}>
      <p className="mdt-text-sm mdt-font-medium mdt-opacity-80">{label}</p>
      <p className="mdt-mt-1 mdt-text-3xl mdt-font-bold">{value}</p>
    </div>
  );
}

function DashboardPage(): React.JSX.Element {
  const { t } = useTranslation('common');
  const navigate = useNavigate();
  const { data, isLoading, isError } = useIncidents();

  const items = data?.items ?? [];

  const stats = useMemo(() => {
    let open = 0, in_progress = 0, resolved = 0;
    items.forEach((inc) => {
      if (inc.status === 'open') open++;
      else if (inc.status === 'in_progress') in_progress++;
      else if (inc.status === 'resolved') resolved++;
    });
    return { total: items.length, open, in_progress, resolved };
  }, [items]);

  const recentIncidents = useMemo(
    () => [...items].sort((a, b) => new Date(b.created_at).getTime() - new Date(a.created_at).getTime()).slice(0, 5),
    [items],
  );

  if (isLoading) {
    return (
      <div className="mdt-p-6 mdt-space-y-6" aria-busy="true">
        <Skeleton className="mdt-h-8 mdt-w-48" />
        <div className="mdt-grid mdt-grid-cols-2 mdt-gap-4 lg:mdt-grid-cols-4">
          {Array.from({ length: 4 }).map((_, i) => (
            <Skeleton key={i} className="mdt-h-24 mdt-w-full mdt-rounded-lg" />
          ))}
        </div>
        <Skeleton className="mdt-h-64 mdt-w-full mdt-rounded-lg" />
      </div>
    );
  }

  if (isError) {
    return (
      <div className="mdt-p-6">
        <PageHeader title={t('dashboard.title')} />
        <p className="mdt-text-sm mdt-text-destructive" role="alert">{t('dashboard.load_error')}</p>
      </div>
    );
  }

  return (
    <div className="mdt-p-6">
      <PageHeader title={t('dashboard.title')} description={t('dashboard.description')} />

      <div className="mdt-grid mdt-grid-cols-2 mdt-gap-4 lg:mdt-grid-cols-4 mdt-mb-8">
        <StatCard label={t('dashboard.total')} value={stats.total} variant="total" />
        <StatCard label={t('dashboard.open')} value={stats.open} variant="open" />
        <StatCard label={t('dashboard.in_progress')} value={stats.in_progress} variant="in_progress" />
        <StatCard label={t('dashboard.resolved')} value={stats.resolved} variant="resolved" />
      </div>

      <div>
        <h2 className="mdt-text-lg mdt-font-semibold mdt-text-foreground mdt-mb-4">{t('dashboard.recent_incidents')}</h2>
        {recentIncidents.length === 0 ? (
          <p className="mdt-text-sm mdt-text-muted-foreground">{t('dashboard.no_incidents')}</p>
        ) : (
          <div className="mdt-overflow-x-auto mdt-rounded-md mdt-border mdt-border-border">
            <table className="mdt-w-full mdt-text-sm">
              <thead>
                <tr className="mdt-border-b mdt-border-border mdt-bg-muted/50">
                  <th className="mdt-px-4 mdt-py-3 mdt-text-left mdt-font-medium">{t('dashboard.col_title')}</th>
                  <th className="mdt-px-4 mdt-py-3 mdt-text-left mdt-font-medium">{t('dashboard.col_status')}</th>
                  <th className="mdt-px-4 mdt-py-3 mdt-text-left mdt-font-medium">{t('dashboard.col_priority')}</th>
                  <th className="mdt-px-4 mdt-py-3 mdt-text-left mdt-font-medium">{t('dashboard.col_created')}</th>
                </tr>
              </thead>
              <tbody>
                {recentIncidents.map((incident: Incident) => (
                  <tr
                    key={incident.id}
                    onClick={() => navigate(`/incidents/${incident.id}`)}
                    onKeyDown={(e) => { if (e.key === 'Enter') navigate(`/incidents/${incident.id}`); }}
                    tabIndex={0}
                    role="link"
                    className="mdt-cursor-pointer mdt-border-b mdt-border-border last:mdt-border-0 hover:mdt-bg-muted/30"
                  >
                    <td className="mdt-px-4 mdt-py-3 mdt-font-medium mdt-text-foreground">{incident.title}</td>
                    <td className="mdt-px-4 mdt-py-3">
                      <StatusBadge label={t(`dashboard.status_${incident.status}`)} variant={STATUS_VARIANT_MAP[incident.status]} />
                    </td>
                    <td className="mdt-px-4 mdt-py-3">
                      <StatusBadge
                        label={t(`dashboard.priority_${incident.priority}`)}
                        variant={incident.priority === 'critical' ? 'error' : incident.priority === 'high' ? 'warning' : 'info'}
                      />
                    </td>
                    <td className="mdt-px-4 mdt-py-3 mdt-text-muted-foreground">
                      {formatDate(incident.created_at, { format: 'relative' })}
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        )}
      </div>
    </div>
  );
}

DashboardPage.displayName = 'DashboardPage';
export default DashboardPage;
