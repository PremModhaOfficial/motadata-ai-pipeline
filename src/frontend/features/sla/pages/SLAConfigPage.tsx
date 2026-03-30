// [traces-to: FE-INC-05.0, FE-INC-05.1, FE-INC-05.3]
import React, { useState } from 'react';
import { useTranslation } from 'react-i18next';
import { PageHeader } from '@/components/common/PageHeader';
import { cn } from '@/utils/cn';

const TABS = ['business_hours', 'sla_targets', 'escalation_rules'] as const;
type SLATab = (typeof TABS)[number];

// Lazy imports for sub-pages
const BusinessHoursPage = React.lazy(() => import('./BusinessHoursPage'));
const SLATargetPage = React.lazy(() => import('./SLATargetPage'));
const EscalationRulesPage = React.lazy(() => import('./EscalationRulesPage'));

function SLAConfigPage(): React.JSX.Element {
  const { t } = useTranslation('sla');
  const [activeTab, setActiveTab] = useState<SLATab>('business_hours');

  return (
    <div className="mdt-p-6">
      <PageHeader title={t('config.title')} description={t('config.description')} />
      <nav className="mdt-mb-6 mdt-flex mdt-border-b mdt-border-border" role="tablist" aria-label={t('config.tabs_label')}>
        {TABS.map((tab) => (
          <button
            key={tab}
            type="button"
            role="tab"
            aria-selected={activeTab === tab}
            onClick={() => setActiveTab(tab)}
            className={cn(
              'mdt-px-4 mdt-py-2.5 mdt-text-sm mdt-font-medium mdt-border-b-2 mdt-transition-colors',
              activeTab === tab
                ? 'mdt-border-primary mdt-text-primary'
                : 'mdt-border-transparent mdt-text-muted-foreground hover:mdt-text-foreground hover:mdt-border-border',
            )}
          >
            {t(`config.tab_${tab}`)}
          </button>
        ))}
      </nav>
      <React.Suspense fallback={
        <div className="mdt-space-y-3" aria-busy="true">
          <div className="mdt-h-8 mdt-w-48 mdt-animate-pulse mdt-rounded mdt-bg-muted" />
          <div className="mdt-h-40 mdt-w-full mdt-animate-pulse mdt-rounded mdt-bg-muted" />
        </div>
      }>
        {activeTab === 'business_hours' && <BusinessHoursPage />}
        {activeTab === 'sla_targets' && <SLATargetPage />}
        {activeTab === 'escalation_rules' && <EscalationRulesPage />}
      </React.Suspense>
    </div>
  );
}

SLAConfigPage.displayName = 'SLAConfigPage';
export default SLAConfigPage;
