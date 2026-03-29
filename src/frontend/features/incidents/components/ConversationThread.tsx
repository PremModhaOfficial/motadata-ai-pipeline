// [traces-to: FE-INC-04.1]
import React, { forwardRef } from 'react';
import { useTranslation } from 'react-i18next';
import { cn } from '@/utils/cn';
import type { ConversationEntry } from '../types';

export interface ConversationThreadProps extends React.HTMLAttributes<HTMLDivElement> {
  entries?: ConversationEntry[];
  isLoading?: boolean;
  incidentId?: string;
}

const ConversationThread = forwardRef<HTMLDivElement, ConversationThreadProps>(
  ({ className, entries: _entries, isLoading: _isLoading, incidentId: _incidentId, ...props }, ref) => {
    const { t } = useTranslation('incidents');

    return (
      <div ref={ref} className={cn('mdt-space-y-4', className)} role="log" aria-label={t('conversation_label', 'Conversation thread')} aria-live="polite" {...props}>
        <p className="mdt-text-sm mdt-text-muted-foreground">{t('conversation_placeholder', 'Conversation thread')}</p>
      </div>
    );
  },
);

ConversationThread.displayName = 'ConversationThread';

export { ConversationThread };
