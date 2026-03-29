// [traces-to: FE-INC-01.2]
import React, { forwardRef } from 'react';
import { useTranslation } from 'react-i18next';
import { cn } from '@/utils/cn';
import type { Incident, IncidentListFilters } from '../types';

export interface IncidentListTableProps extends React.HTMLAttributes<HTMLDivElement> {
  incidents?: Incident[];
  isLoading?: boolean;
  filters?: IncidentListFilters;
  onRowClick?: (incidentId: string) => void;
  onSort?: (column: string, direction: 'asc' | 'desc') => void;
}

const IncidentListTable = forwardRef<HTMLDivElement, IncidentListTableProps>(
  ({ className, incidents: _incidents, isLoading: _isLoading, filters: _filters, onRowClick: _onRowClick, onSort: _onSort, ...props }, ref) => {
    const { t } = useTranslation('incidents');

    // TODO: Wire with DuckDB for client-side sort/filter
    return (
      <div ref={ref} className={cn('mdt-w-full', className)} role="table" aria-label={t('incident_list_label', 'Incident list')} {...props}>
        <p className="mdt-text-sm mdt-text-muted-foreground">{t('list_placeholder', 'Incident list table')}</p>
      </div>
    );
  },
);

IncidentListTable.displayName = 'IncidentListTable';

export { IncidentListTable };
