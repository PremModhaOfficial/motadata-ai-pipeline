// [traces-to: FE-INC-01.3]
import React, { forwardRef } from 'react';
import { useTranslation } from 'react-i18next';
import { cn } from '@/utils/cn';
import type { AuditEntry } from '../types';

export interface AuditTrailTabProps extends React.HTMLAttributes<HTMLDivElement> {
  entries?: AuditEntry[];
  isLoading?: boolean;
  incidentId?: string;
}

const AuditTrailTab = forwardRef<HTMLDivElement, AuditTrailTabProps>(
  ({ className, entries: _entries, isLoading: _isLoading, incidentId: _incidentId, ...props }, ref) => {
    const { t } = useTranslation('incidents');

    return (
      <div ref={ref} className={cn('mdt-space-y-3', className)} role="log" aria-label={t('audit_trail_label', 'Audit trail')} {...props}>
        <p className="mdt-text-sm mdt-text-muted-foreground">{t('audit_placeholder', 'Audit trail')}</p>
      </div>
    );
  },
);

AuditTrailTab.displayName = 'AuditTrailTab';

export { AuditTrailTab };
