// [traces-to: FE-INC-01.3]
import React, { forwardRef } from 'react';
import { useTranslation } from 'react-i18next';
import { cn } from '@/utils/cn';
import type { AuditEntry } from '../types';

export interface AuditEntryCardProps extends React.HTMLAttributes<HTMLDivElement> {
  entry?: AuditEntry;
}

const AuditEntryCard = forwardRef<HTMLDivElement, AuditEntryCardProps>(
  ({ className, entry: _entry, ...props }, ref) => {
    const { t } = useTranslation('incidents');

    return (
      <div ref={ref} className={cn('mdt-rounded-md mdt-border mdt-border-border mdt-bg-background mdt-p-3', className)} aria-label={t('audit_entry_label', 'Audit entry')} {...props}>
        <p className="mdt-text-sm mdt-text-muted-foreground">{t('audit_entry_placeholder', 'Audit entry')}</p>
      </div>
    );
  },
);

AuditEntryCard.displayName = 'AuditEntryCard';

export { AuditEntryCard };
