// [traces-to: FE-INC-01.2]
import React, { forwardRef } from 'react';
import { useTranslation } from 'react-i18next';
import { cn } from '@/utils/cn';
import type { FilterPreset } from '../types';

export interface FilterPresetSelectorProps extends React.HTMLAttributes<HTMLDivElement> {
  presets?: FilterPreset[];
  activePresetId?: string;
  onSelectPreset?: (presetId: string) => void;
  onSavePreset?: () => void;
  onDeletePreset?: (presetId: string) => void;
}

const FilterPresetSelector = forwardRef<HTMLDivElement, FilterPresetSelectorProps>(
  ({ className, presets: _presets, activePresetId: _activePresetId, onSelectPreset: _onSelectPreset, onSavePreset: _onSavePreset, onDeletePreset: _onDeletePreset, ...props }, ref) => {
    const { t } = useTranslation('incidents');

    return (
      <div ref={ref} className={cn('mdt-flex mdt-items-center mdt-gap-2', className)} aria-label={t('preset_selector_label', 'Filter presets')} {...props}>
        <p className="mdt-text-sm mdt-text-muted-foreground">{t('preset_placeholder', 'Filter preset selector')}</p>
      </div>
    );
  },
);

FilterPresetSelector.displayName = 'FilterPresetSelector';

export { FilterPresetSelector };
