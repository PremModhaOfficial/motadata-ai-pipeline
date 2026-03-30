// [traces-to: FE-INC-04.3]
import React, { forwardRef } from 'react';
import { useTranslation } from 'react-i18next';
import { cn } from '@/utils/cn';
import { EmptyState } from '@/components/common/EmptyState';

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
  (
    { className, watchers, isCurrentUserWatching, onRemoveWatcher, onToggleSelfWatch, ...props },
    ref,
  ) => {
    const { t } = useTranslation('incidents');
    const items = watchers ?? [];

    return (
      <div
        ref={ref}
        className={cn('mdt-space-y-4', className)}
        aria-label={t('collaboration.watchers')}
        {...props}
      >
        <div className="mdt-flex mdt-items-center mdt-justify-between">
          <h3 className="mdt-text-sm mdt-font-medium mdt-text-foreground">
            {t('collaboration.watchers')} ({items.length})
          </h3>
          {onToggleSelfWatch && (
            <button
              type="button"
              onClick={onToggleSelfWatch}
              className={cn(
                'mdt-rounded-md mdt-px-3 mdt-py-1.5 mdt-text-sm mdt-font-medium',
                'focus-visible:mdt-outline-2',
                isCurrentUserWatching
                  ? 'mdt-border mdt-border-input mdt-bg-background mdt-text-foreground hover:mdt-bg-muted'
                  : 'mdt-bg-primary mdt-text-primary-foreground hover:mdt-bg-primary/90',
              )}
            >
              {isCurrentUserWatching
                ? t('collaboration.unwatch')
                : t('collaboration.watch')}
            </button>
          )}
        </div>

        {items.length === 0 ? (
          <EmptyState
            title={t('collaboration.no_watchers')}
            description={t('collaboration.no_watchers_desc')}
          />
        ) : (
          <ul className="mdt-space-y-2" role="list">
            {items.map((watcher) => (
              <li
                key={watcher.id}
                className="mdt-flex mdt-items-center mdt-justify-between mdt-rounded-md mdt-border mdt-border-border mdt-px-3 mdt-py-2"
              >
                <div>
                  <p className="mdt-text-sm mdt-font-medium mdt-text-foreground">
                    {watcher.name}
                  </p>
                  <p className="mdt-text-xs mdt-text-muted-foreground">{watcher.email}</p>
                </div>
                {onRemoveWatcher && (
                  <button
                    type="button"
                    onClick={() => onRemoveWatcher(watcher.id)}
                    aria-label={t('collaboration.remove_watcher_label', { name: watcher.name })}
                    className={cn(
                      'mdt-rounded-md mdt-px-2 mdt-py-1 mdt-text-xs mdt-text-destructive',
                      'hover:mdt-bg-destructive/10 focus-visible:mdt-outline-2',
                    )}
                  >
                    {t('collaboration.remove')}
                  </button>
                )}
              </li>
            ))}
          </ul>
        )}
      </div>
    );
  },
);

WatcherPanel.displayName = 'WatcherPanel';

export { WatcherPanel };
