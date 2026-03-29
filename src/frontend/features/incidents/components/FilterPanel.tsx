// [traces-to: FE-INC-01.2]
import React, { forwardRef } from 'react';
import { useTranslation } from 'react-i18next';
import { cn } from '@/utils/cn';
import type { IncidentListFilters } from '../types';

export interface FilterPanelProps extends React.HTMLAttributes<HTMLDivElement> {
  filters?: IncidentListFilters;
  onFilterChange?: (filters: IncidentListFilters) => void;
  onReset?: () => void;
}

const FilterPanel = forwardRef<HTMLDivElement, FilterPanelProps>(
  ({ className, filters: _filters, onFilterChange: _onFilterChange, onReset: _onReset, ...props }, ref) => {
    const { t } = useTranslation('incidents');

    return (
      <div ref={ref} className={cn('mdt-space-y-4 mdt-rounded-lg mdt-border mdt-border-border mdt-bg-background mdt-p-4', className)} role="search" aria-label={t('filter_panel_label', 'Incident filters')} {...props}>
        <p className="mdt-text-sm mdt-text-muted-foreground">{t('filter_placeholder', 'Filter panel')}</p>
      </div>
    );
  },
);

FilterPanel.displayName = 'FilterPanel';

export { FilterPanel };
