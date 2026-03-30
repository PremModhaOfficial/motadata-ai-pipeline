// [traces-to: FE-FND-07.1]
import React, { forwardRef } from 'react';
import { useTranslation } from 'react-i18next';
import { cn } from '@/utils/cn';
import type { BrandingSettings } from '../types';

export interface BrandingSettingsPanelProps extends React.HTMLAttributes<HTMLDivElement> {
  settings?: BrandingSettings;
  onSave?: (values: BrandingSettings) => void;
  isSaving?: boolean;
}

const BrandingSettingsPanel = forwardRef<HTMLDivElement, BrandingSettingsPanelProps>(
  ({ className, settings: _settings, onSave: _onSave, isSaving: _isSaving, ...props }, ref) => {
    const { t } = useTranslation('account');

    return (
      <div
        ref={ref}
        className={cn('mdt-rounded-lg mdt-border mdt-border-border mdt-bg-background mdt-p-6', className)}
        aria-label={t('branding_panel_label', 'Branding settings')}
        {...props}
      >
        <h3 className="mdt-text-lg mdt-font-semibold mdt-text-foreground">
          {t('branding_title', 'Branding')}
        </h3>
        <p className="mdt-mt-2 mdt-text-sm mdt-text-muted-foreground">
          {t('branding_placeholder', 'Branding settings panel')}
        </p>
      </div>
    );
  },
);

BrandingSettingsPanel.displayName = 'BrandingSettingsPanel';

export { BrandingSettingsPanel };
