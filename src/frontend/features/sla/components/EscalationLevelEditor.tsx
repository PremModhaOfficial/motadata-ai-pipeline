// [traces-to: FE-INC-05.3]
import React, { forwardRef } from 'react';
import { useTranslation } from 'react-i18next';
import { cn } from '@/utils/cn';
import type { EscalationLevel } from '../types';

export interface EscalationLevelEditorProps extends React.HTMLAttributes<HTMLDivElement> {
  levels?: EscalationLevel[];
  onLevelsChange?: (levels: EscalationLevel[]) => void;
  onAddLevel?: () => void;
  onRemoveLevel?: (index: number) => void;
}

const EscalationLevelEditor = forwardRef<HTMLDivElement, EscalationLevelEditorProps>(
  ({ className, levels: _levels, onLevelsChange: _onLevelsChange, onAddLevel: _onAddLevel, onRemoveLevel: _onRemoveLevel, ...props }, ref) => {
    const { t } = useTranslation('sla');

    return (
      <div ref={ref} className={cn('mdt-space-y-4', className)} aria-label={t('escalation_level_label', 'Escalation levels')} {...props}>
        <p className="mdt-text-sm mdt-text-muted-foreground">{t('escalation_level_placeholder', 'Escalation level editor')}</p>
      </div>
    );
  },
);

EscalationLevelEditor.displayName = 'EscalationLevelEditor';

export { EscalationLevelEditor };
