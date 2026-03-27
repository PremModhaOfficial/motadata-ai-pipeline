// [traces-to: US-INC-01.3.01]
// PLACEHOLDER — to be replaced by page-generator agent in Wave 2A
import { forwardRef } from 'react';
import { useTranslation } from 'react-i18next';

export const IncidentListPage = forwardRef<HTMLDivElement>((_, ref) => {
  const { t } = useTranslation('common');

  return (
    <div ref={ref} className="mdt-p-6">
      <h1 className="mdt-text-2xl mdt-font-bold mdt-text-foreground">
        {t('nav.incidents')}
      </h1>
      <p className="mdt-mt-2 mdt-text-muted-foreground">
        {t('loading')}
      </p>
    </div>
  );
});

IncidentListPage.displayName = 'IncidentListPage';
