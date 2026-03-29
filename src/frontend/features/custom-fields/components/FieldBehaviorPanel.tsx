// [traces-to: FE-INC-03.2]
import React, { forwardRef } from 'react';
import { useTranslation } from 'react-i18next';
import { cn } from '@/utils/cn';

export interface FieldBehaviorPanelProps extends React.HTMLAttributes<HTMLDivElement> {
  fieldId?: string;
  onSave?: () => void;
  isSaving?: boolean;
}

const FieldBehaviorPanel = forwardRef<HTMLDivElement, FieldBehaviorPanelProps>(
  ({ className, fieldId: _fieldId, onSave: _onSave, isSaving: _isSaving, ...props }, ref) => {
    const { t } = useTranslation('custom-fields');

    return (
      <div ref={ref} className={cn('mdt-space-y-4 mdt-rounded-lg mdt-border mdt-border-border mdt-bg-background mdt-p-4', className)} aria-label={t('behavior_panel_label', 'Field behavior')} {...props}>
        <p className="mdt-text-sm mdt-text-muted-foreground">{t('behavior_placeholder', 'Field behavior panel')}</p>
      </div>
    );
  },
);

FieldBehaviorPanel.displayName = 'FieldBehaviorPanel';

export { FieldBehaviorPanel };
