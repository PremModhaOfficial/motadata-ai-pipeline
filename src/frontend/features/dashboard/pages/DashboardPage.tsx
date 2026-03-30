// [traces-to: FE-DASH-01]
import React from 'react';
import { useTranslation } from 'react-i18next';
import { PageHeader } from '@/components/common/PageHeader';
import { IncidentStatsCard } from '../components/IncidentStatsCard';
import { SLAComplianceCard } from '../components/SLAComplianceCard';
import { RecentIncidentsList } from '../components/RecentIncidentsList';
import { IncidentsByPriorityChart } from '../components/IncidentsByPriorityChart';
import { IncidentsByStatusChart } from '../components/IncidentsByStatusChart';
import {
  useDashboardStats,
  useSLACompliance,
  useRecentIncidents,
  useIncidentsByPriority,
  useIncidentsByStatus,
} from '../services/dashboard-hooks';

function DashboardPage(): React.JSX.Element {
  const { t } = useTranslation('dashboard');
  const stats = useDashboardStats();
  const sla = useSLACompliance();
  const recent = useRecentIncidents();
  const byPriority = useIncidentsByPriority();
  const byStatus = useIncidentsByStatus();

  return (
    <div className="mdt-p-6 mdt-space-y-6">
      <PageHeader title={t('title')} description={t('description')} />

      <IncidentStatsCard stats={stats.data} isLoading={stats.isLoading} />

      <div className="mdt-grid mdt-grid-cols-1 mdt-gap-6 lg:mdt-grid-cols-2">
        <SLAComplianceCard stats={sla.data} isLoading={sla.isLoading} />
        <IncidentsByPriorityChart data={byPriority.data} isLoading={byPriority.isLoading} />
      </div>

      <div className="mdt-grid mdt-grid-cols-1 mdt-gap-6 lg:mdt-grid-cols-2">
        <IncidentsByStatusChart data={byStatus.data} isLoading={byStatus.isLoading} />
        <RecentIncidentsList incidents={recent.data} isLoading={recent.isLoading} />
      </div>
    </div>
  );
}

DashboardPage.displayName = 'DashboardPage';
export default DashboardPage;
