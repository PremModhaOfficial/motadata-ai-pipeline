// [traces-to: FE-INC-04.1]
import React, { forwardRef } from 'react';
import { useTranslation } from 'react-i18next';
import { cn } from '@/utils/cn';

export interface ConversationEntryFormProps extends React.HTMLAttributes<HTMLFormElement> {
  incidentId?: string;
  onSubmit?: (e: React.FormEvent<HTMLFormElement>) => void;
  isSubmitting?: boolean;
}

const ConversationEntryForm = forwardRef<HTMLFormElement, ConversationEntryFormProps>(
  ({ className, incidentId: _incidentId, onSubmit, isSubmitting: _isSubmitting, ...props }, ref) => {
    const { t } = useTranslation('incidents');

    return (
      <form ref={ref} className={cn('mdt-space-y-3', className)} onSubmit={onSubmit} aria-label={t('conversation_form_label', 'Add conversation entry')} noValidate {...props}>
        <p className="mdt-text-sm mdt-text-muted-foreground">{t('conversation_form_placeholder', 'Conversation entry form')}</p>
      </form>
    );
  },
);

ConversationEntryForm.displayName = 'ConversationEntryForm';

export { ConversationEntryForm };
