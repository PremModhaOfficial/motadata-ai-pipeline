// [traces-to: FE-INC-04.4]
import React, { forwardRef } from 'react';
import { useTranslation } from 'react-i18next';
import { cn } from '@/utils/cn';
import type { IncidentTask } from '../types';

export interface TaskPanelProps extends React.HTMLAttributes<HTMLDivElement> {
  tasks?: IncidentTask[];
  incidentId?: string;
  isLoading?: boolean;
  onAddTask?: () => void;
  onEditTask?: (taskId: string) => void;
  onDeleteTask?: (taskId: string) => void;
}

const TaskPanel = forwardRef<HTMLDivElement, TaskPanelProps>(
  ({ className, tasks: _tasks, incidentId: _incidentId, isLoading: _isLoading, onAddTask: _onAddTask, onEditTask: _onEditTask, onDeleteTask: _onDeleteTask, ...props }, ref) => {
    const { t } = useTranslation('incidents');

    return (
      <div ref={ref} className={cn('mdt-space-y-3', className)} aria-label={t('task_panel_label', 'Tasks')} {...props}>
        <p className="mdt-text-sm mdt-text-muted-foreground">{t('task_placeholder', 'Task panel')}</p>
      </div>
    );
  },
);

TaskPanel.displayName = 'TaskPanel';

export { TaskPanel };
