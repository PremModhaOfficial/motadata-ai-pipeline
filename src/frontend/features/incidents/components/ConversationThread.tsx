// [traces-to: FE-INC-04.1]
import React, { forwardRef } from 'react';
import { useTranslation } from 'react-i18next';
import { cn } from '@/utils/cn';
import { Skeleton } from '@/components/common/Skeleton';
import { EmptyState } from '@/components/common/EmptyState';
import { formatDate } from '@/utils/format';
import type { ConversationEntry, ConversationVisibility } from '../types';

export interface ConversationThreadProps extends React.HTMLAttributes<HTMLDivElement> {
  entries?: ConversationEntry[];
  isLoading?: boolean;
  incidentId?: string;
  onDelete?: (entryId: string) => void;
  currentUserId?: string;
}

function VisibilityBadge({ visibility }: { visibility: ConversationVisibility }) {
  const { t } = useTranslation('incidents');
  const isPrivate = visibility === 'private';
  return (
    <span
      className={cn(
        'mdt-inline-flex mdt-items-center mdt-rounded-full mdt-px-2 mdt-py-0.5 mdt-text-xs mdt-font-medium',
        isPrivate
          ? 'mdt-bg-yellow-100 mdt-text-yellow-800 dark:mdt-bg-yellow-900 dark:mdt-text-yellow-100'
          : 'mdt-bg-blue-100 mdt-text-blue-800 dark:mdt-bg-blue-900 dark:mdt-text-blue-100',
      )}
    >
      {t(`collaboration.visibility_${visibility}`)}
    </span>
  );
}

const ConversationThread = forwardRef<HTMLDivElement, ConversationThreadProps>(
  ({ className, entries, isLoading, onDelete, currentUserId, ...props }, ref) => {
    const { t } = useTranslation('incidents');

    if (isLoading) {
      return (
        <div ref={ref} className={cn('mdt-space-y-4', className)} aria-busy="true" {...props}>
          {Array.from({ length: 3 }).map((_, i) => (
            <Skeleton key={i} className="mdt-h-20 mdt-w-full mdt-rounded-md" />
          ))}
        </div>
      );
    }

    const items = entries ?? [];

    if (items.length === 0) {
      return (
        <div ref={ref} className={className} {...props}>
          <EmptyState
            title={t('collaboration.no_conversations')}
            description={t('collaboration.no_conversations_desc')}
          />
        </div>
      );
    }

    return (
      <div
        ref={ref}
        className={cn('mdt-space-y-4', className)}
        role="log"
        aria-label={t('collaboration.conversation_thread')}
        aria-live="polite"
        {...props}
      >
        {items.map((entry) => (
          <article
            key={entry.id}
            className="mdt-rounded-md mdt-border mdt-border-border mdt-p-4"
          >
            <div className="mdt-flex mdt-items-start mdt-justify-between mdt-gap-2">
              <div className="mdt-flex mdt-items-center mdt-gap-2">
                <span className="mdt-text-sm mdt-font-medium mdt-text-foreground">
                  {entry.author_name}
                </span>
                <VisibilityBadge visibility={entry.visibility} />
                <time
                  dateTime={entry.created_at}
                  className="mdt-text-xs mdt-text-muted-foreground"
                >
                  {formatDate(entry.created_at, { format: 'relative' })}
                </time>
              </div>
              {currentUserId === entry.author_id && onDelete && (
                <button
                  type="button"
                  onClick={() => onDelete(entry.id)}
                  aria-label={t('collaboration.delete_entry')}
                  className={cn(
                    'mdt-rounded-md mdt-px-2 mdt-py-1 mdt-text-xs mdt-text-destructive',
                    'hover:mdt-bg-destructive/10 focus-visible:mdt-outline-2',
                  )}
                >
                  {t('collaboration.delete')}
                </button>
              )}
            </div>
            <p className="mdt-mt-2 mdt-text-sm mdt-text-foreground mdt-whitespace-pre-wrap">
              {entry.body}
            </p>
          </article>
        ))}
      </div>
    );
  },
);

ConversationThread.displayName = 'ConversationThread';

export { ConversationThread };
