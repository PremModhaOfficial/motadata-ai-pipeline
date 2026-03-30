// [traces-to: FE-INC-01.2]
import React, { forwardRef } from 'react';
import { useTranslation } from 'react-i18next';
import { cn } from '@/utils/cn';
import type { Incident } from '../types';

export interface IncidentKanbanBoardProps extends React.HTMLAttributes<HTMLDivElement> {
  incidents?: Incident[];
  isLoading?: boolean;
  onCardClick?: (incidentId: string) => void;
  onStatusChange?: (incidentId: string, newStatus: string) => void;
}

const IncidentKanbanBoard = forwardRef<HTMLDivElement, IncidentKanbanBoardProps>(
  ({ className, incidents: _incidents, isLoading: _isLoading, onCardClick: _onCardClick, onStatusChange: _onStatusChange, ...props }, ref) => {
    const { t } = useTranslation('incidents');

    return (
      <div ref={ref} className={cn('mdt-flex mdt-gap-4 mdt-overflow-x-auto', className)} role="region" aria-label={t('kanban_label', 'Incident kanban board')} {...props}>
        <p className="mdt-text-sm mdt-text-muted-foreground">{t('kanban_placeholder', 'Incident kanban board')}</p>
      </div>
    );
  },
);

IncidentKanbanBoard.displayName = 'IncidentKanbanBoard';

export { IncidentKanbanBoard };
