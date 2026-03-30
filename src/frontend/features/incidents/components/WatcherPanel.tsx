// [traces-to: FE-INC-04.3]
import React, { forwardRef } from 'react';
import { useTranslation } from 'react-i18next';
import { cn } from '@/utils/cn';

export interface WatcherInfo {
  id: string;
  name: string;
  email: string;
}

export interface WatcherPanelProps extends React.HTMLAttributes<HTMLDivElement> {
  watchers?: WatcherInfo[];
  incidentId?: string;
  isCurrentUserWatching?: boolean;
  onAddWatcher?: (userId: string) => void;
  onRemoveWatcher?: (userId: string) => void;
  onToggleSelfWatch?: () => void;
}

const WatcherPanel = forwardRef<HTMLDivElement, WatcherPanelProps>(
  ({ className, watchers: _watchers, incidentId: _incidentId, isCurrentUserWatching: _isCurrentUserWatching, onAddWatcher: _onAddWatcher, onRemoveWatcher: _onRemoveWatcher, onToggleSelfWatch: _onToggleSelfWatch, ...props }, ref) => {
    const { t } = useTranslation('incidents');

    return (
      <div ref={ref} className={cn('mdt-space-y-3', className)} aria-label={t('watcher_panel_label', 'Watchers')} {...props}>
        <p className="mdt-text-sm mdt-text-muted-foreground">{t('watcher_placeholder', 'Watcher panel')}</p>
      </div>
    );
  },
);

WatcherPanel.displayName = 'WatcherPanel';

export { WatcherPanel };
