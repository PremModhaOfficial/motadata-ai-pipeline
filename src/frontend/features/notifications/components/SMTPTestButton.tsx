// [traces-to: EP-FND-06]
import { forwardRef } from 'react';
import { useTranslation } from 'react-i18next';
import { cn } from '@/utils/cn';
import { useTestSMTP } from '../services/notification-hooks';

const SMTPTestButton = forwardRef<HTMLButtonElement>(function SMTPTestButton(_props, ref) {
  const { t } = useTranslation('notifications');
  const testMutation = useTestSMTP();

  return (
    <div className="mdt-flex mdt-items-center mdt-gap-3">
      <button
        ref={ref}
        type="button"
        onClick={() => testMutation.mutate()}
        disabled={testMutation.isPending}
        className={cn(
          'mdt-rounded-md mdt-border mdt-border-border mdt-px-4 mdt-py-2 mdt-text-sm mdt-font-medium mdt-text-foreground',
          'hover:mdt-bg-accent disabled:mdt-pointer-events-none disabled:mdt-opacity-50',
        )}
      >
        {testMutation.isPending ? t('smtp.testing') : t('smtp.test_connection')}
      </button>
      {testMutation.isSuccess && (
        <p className="mdt-text-sm mdt-text-green-600" role="status">
          {testMutation.data?.message ?? t('smtp.test_success')}
        </p>
      )}
      {testMutation.isError && (
        <p className="mdt-text-sm mdt-text-destructive" role="alert">
          {testMutation.error?.message ?? t('smtp.test_failed')}
        </p>
      )}
    </div>
  );
});

SMTPTestButton.displayName = 'SMTPTestButton';
export { SMTPTestButton };
