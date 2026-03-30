// [traces-to: FE-FND-07.1, FE-FND-07.2]
import React, { useState } from 'react';
import { useTranslation } from 'react-i18next';
import { PageHeader } from '@/components/common/PageHeader';
import { cn } from '@/utils/cn';
import { AccountInfoForm } from '../components/AccountInfoForm';
import { BrandingForm } from '../components/BrandingForm';
import { LocaleSettings } from '../components/LocaleSettings';
import { LogoUploader } from '../components/LogoUploader';
import { useBranding } from '../services/settings-hooks';

type Tab = 'account' | 'branding' | 'locale';

function AccountSettingsPage(): React.JSX.Element {
  const { t } = useTranslation('settings');
  const [activeTab, setActiveTab] = useState<Tab>('account');
  const { data: branding } = useBranding();

  const tabs: { id: Tab; label: string }[] = [
    { id: 'account', label: t('tab_account') },
    { id: 'branding', label: t('branding') },
    { id: 'locale', label: t('locale') },
  ];

  return (
    <div className="mdt-p-6">
      <PageHeader title={t('title')} description={t('description')} />

      {/* Tab bar */}
      <div className="mdt-mb-6 mdt-border-b mdt-border-border" role="tablist" aria-label={t('title')}>
        <div className="mdt-flex mdt-gap-0">
          {tabs.map((tab) => (
            <button
              key={tab.id}
              role="tab"
              aria-selected={activeTab === tab.id}
              aria-controls={`panel-${tab.id}`}
              onClick={() => setActiveTab(tab.id)}
              className={cn(
                'mdt-px-4 mdt-py-2.5 mdt-text-sm mdt-font-medium mdt-transition-colors',
                activeTab === tab.id
                  ? 'mdt-border-b-2 mdt-border-primary mdt-text-foreground'
                  : 'mdt-text-muted-foreground hover:mdt-text-foreground',
              )}
            >
              {tab.label}
            </button>
          ))}
        </div>
      </div>

      {/* Tab panels */}
      <div className="mdt-max-w-2xl">
        {activeTab === 'account' && (
          <div id="panel-account" role="tabpanel">
            <AccountInfoForm />
          </div>
        )}

        {activeTab === 'branding' && (
          <div id="panel-branding" role="tabpanel" className="mdt-space-y-6">
            <section className="mdt-rounded-md mdt-border mdt-border-border mdt-p-5">
              <h2 className="mdt-mb-3 mdt-text-base mdt-font-semibold mdt-text-foreground">
                {t('logo_heading')}
              </h2>
              <LogoUploader currentLogoUrl={branding?.logo_url} />
            </section>
            <section className="mdt-rounded-md mdt-border mdt-border-border mdt-p-5">
              <h2 className="mdt-mb-4 mdt-text-base mdt-font-semibold mdt-text-foreground">
                {t('branding_colors')}
              </h2>
              <BrandingForm />
            </section>
          </div>
        )}

        {activeTab === 'locale' && (
          <div id="panel-locale" role="tabpanel">
            <LocaleSettings />
          </div>
        )}
      </div>
    </div>
  );
}

AccountSettingsPage.displayName = 'AccountSettingsPage';
export default AccountSettingsPage;
