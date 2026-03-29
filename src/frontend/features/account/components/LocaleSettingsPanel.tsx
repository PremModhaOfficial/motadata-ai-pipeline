// [traces-to: FE-FND-07.2]
import React, { forwardRef } from 'react';
import { useTranslation } from 'react-i18next';
import { cn } from '@/utils/cn';
import type { LocaleSettings } from '../types';

export interface LocaleSettingsPanelProps extends React.HTMLAttributes<HTMLDivElement> {
  settings?: LocaleSettings;
  onSave?: (values: LocaleSettings) => void;
  isSaving?: boolean;
}

const LocaleSettingsPanel = forwardRef<HTMLDivElement, LocaleSettingsPanelProps>(
  ({ className, settings: _settings, onSave: _onSave, isSaving: _isSaving, ...props }, ref) => {
    const { t } = useTranslation('account');

    return (
      <div
        ref={ref}
        className={cn('mdt-rounded-lg mdt-border mdt-border-border mdt-bg-background mdt-p-6', className)}
        aria-label={t('locale_panel_label', 'Locale settings')}
        {...props}
      >
        <h3 className="mdt-text-lg mdt-font-semibold mdt-text-foreground">
          {t('locale_title', 'Locale & Regional')}
        </h3>
        <p className="mdt-mt-2 mdt-text-sm mdt-text-muted-foreground">
          {t('locale_placeholder', 'Locale settings panel')}
        </p>
      </div>
    );
  },
);

LocaleSettingsPanel.displayName = 'LocaleSettingsPanel';

export { LocaleSettingsPanel };
