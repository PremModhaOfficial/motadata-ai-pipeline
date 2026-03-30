// [traces-to: EP-FND-06]
import { forwardRef } from 'react';
import { useTranslation } from 'react-i18next';
import { cn } from '@/utils/cn';
import { Skeleton } from '@/components/common/Skeleton';
import { useDeliveryLog } from '../services/notification-hooks';
import type { DeliveryLogEntry } from '../types';

const statusStyles: Record<string, string> = {
  sent: 'mdt-bg-green-100 mdt-text-green-700 dark:mdt-bg-green-950 dark:mdt-text-green-300',
  failed: 'mdt-bg-red-100 mdt-text-red-700 dark:mdt-bg-red-950 dark:mdt-text-red-300',
  pending: 'mdt-bg-yellow-100 mdt-text-yellow-700 dark:mdt-bg-yellow-950 dark:mdt-text-yellow-300',
  bounced: 'mdt-bg-orange-100 mdt-text-orange-700 dark:mdt-bg-orange-950 dark:mdt-text-orange-300',
};

const DeliveryLogTable = forwardRef<HTMLDivElement>(function DeliveryLogTable(_props, ref) {
  const { t } = useTranslation('notifications');
  const { data, isLoading, isError, error } = useDeliveryLog();

  if (isLoading) {
    return (
      <div className="mdt-space-y-3" aria-busy="true">
        {Array.from({ length: 5 }).map((_, i) => (
          <Skeleton key={i} className="mdt-h-12 mdt-w-full" />
        ))}
      </div>
    );
  }

  if (isError) {
    return (
      <p className="mdt-text-sm mdt-text-destructive" role="alert">
        {(error as Error)?.message ?? t('errors.load_failed')}
      </p>
    );
  }

  const entries = data?.items ?? [];

  if (entries.length === 0) {
    return (
      <div ref={ref} className="mdt-py-8 mdt-text-center mdt-text-sm mdt-text-muted-foreground">
        {t('delivery.empty')}
      </div>
    );
  }

  return (
    <div ref={ref} className="mdt-overflow-x-auto mdt-rounded-md mdt-border mdt-border-border">
      <table className="mdt-w-full mdt-text-sm">
        <thead>
          <tr className="mdt-border-b mdt-border-border mdt-bg-muted/50">
            <th className="mdt-px-4 mdt-py-3 mdt-text-left mdt-font-medium">{t('delivery.recipient')}</th>
            <th className="mdt-px-4 mdt-py-3 mdt-text-left mdt-font-medium">{t('delivery.subject')}</th>
            <th className="mdt-px-4 mdt-py-3 mdt-text-left mdt-font-medium">{t('delivery.template')}</th>
            <th className="mdt-px-4 mdt-py-3 mdt-text-center mdt-font-medium">{t('delivery.status')}</th>
            <th className="mdt-px-4 mdt-py-3 mdt-text-left mdt-font-medium">{t('delivery.sent_at')}</th>
          </tr>
        </thead>
        <tbody>
          {entries.map((entry: DeliveryLogEntry) => (
            <tr key={entry.id} className="mdt-border-b mdt-border-border last:mdt-border-0">
              <td className="mdt-px-4 mdt-py-3 mdt-text-foreground">{entry.recipient}</td>
              <td className="mdt-px-4 mdt-py-3 mdt-text-foreground">{entry.subject}</td>
              <td className="mdt-px-4 mdt-py-3 mdt-text-muted-foreground">{entry.template_name}</td>
              <td className="mdt-px-4 mdt-py-3 mdt-text-center">
                <span
                  className={cn(
                    'mdt-inline-flex mdt-rounded-full mdt-px-2 mdt-py-0.5 mdt-text-xs mdt-font-medium',
                    statusStyles[entry.status] ?? statusStyles.pending,
                  )}
                  title={entry.error_message}
                >
                  {t(`delivery.status_${entry.status}`)}
                </span>
              </td>
              <td className="mdt-px-4 mdt-py-3 mdt-text-muted-foreground">
                {new Date(entry.sent_at).toLocaleString()}
              </td>
            </tr>
          ))}
        </tbody>
      </table>
    </div>
  );
});

DeliveryLogTable.displayName = 'DeliveryLogTable';
export { DeliveryLogTable };
