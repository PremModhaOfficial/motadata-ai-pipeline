// [traces-to: FE-INC-04.2]
import React, { forwardRef } from 'react';
import { useTranslation } from 'react-i18next';
import { cn } from '@/utils/cn';

export interface WorklogEntryFormProps extends React.HTMLAttributes<HTMLFormElement> {
  incidentId?: string;
  onSubmit?: (e: React.FormEvent<HTMLFormElement>) => void;
  isSubmitting?: boolean;
}

const WorklogEntryForm = forwardRef<HTMLFormElement, WorklogEntryFormProps>(
  ({ className, incidentId: _incidentId, onSubmit, isSubmitting: _isSubmitting, ...props }, ref) => {
    const { t } = useTranslation('incidents');

    return (
      <form ref={ref} className={cn('mdt-space-y-3', className)} onSubmit={onSubmit} aria-label={t('worklog_form_label', 'Add worklog entry')} noValidate {...props}>
        <p className="mdt-text-sm mdt-text-muted-foreground">{t('worklog_form_placeholder', 'Worklog entry form')}</p>
      </form>
    );
  },
);

WorklogEntryForm.displayName = 'WorklogEntryForm';

export { WorklogEntryForm };
