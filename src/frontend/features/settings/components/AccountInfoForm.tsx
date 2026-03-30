// [traces-to: EP-FND-07]
import { forwardRef } from 'react';
import { useForm } from 'react-hook-form';
import { zodResolver } from '@hookform/resolvers/zod';
import { useTranslation } from 'react-i18next';
import { useQueryClient } from '@tanstack/react-query';
import { cn } from '@/utils/cn';
import { Skeleton } from '@/components/common/Skeleton';
import { useAccountSettings, useUpdateAccountSettings, settingsKeys } from '../services/settings-hooks';
import { accountInfoSchema, type AccountInfoFormValues } from '../types';

const inputClasses = [
  'mdt-w-full mdt-rounded-md mdt-border mdt-border-input mdt-bg-background mdt-px-3 mdt-py-2 mdt-text-sm mdt-text-foreground',
  'placeholder:mdt-text-muted-foreground focus:mdt-outline-none focus:mdt-ring-2 focus:mdt-ring-ring',
].join(' ');

const DATE_FORMATS = ['DD/MM/YYYY', 'MM/DD/YYYY', 'YYYY-MM-DD'];

const AccountInfoForm = forwardRef<HTMLFormElement>(function AccountInfoForm(_props, ref) {
  const { t } = useTranslation('settings');
  const queryClient = useQueryClient();
  const { data: settings, isLoading } = useAccountSettings();

  const {
    register,
    handleSubmit,
    formState: { errors },
  } = useForm<AccountInfoFormValues>({
    resolver: zodResolver(accountInfoSchema),
    values: settings
      ? { account_name: settings.account_name, timezone: settings.timezone, date_format: settings.date_format }
      : undefined,
  });

  const updateMutation = useUpdateAccountSettings({
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: settingsKeys.account() });
    },
  });

  if (isLoading) {
    return (
      <div className="mdt-space-y-4" aria-busy="true">
        {Array.from({ length: 3 }).map((_, i) => (
          <Skeleton key={i} className="mdt-h-10 mdt-w-full" />
        ))}
      </div>
    );
  }

  return (
    <form ref={ref} onSubmit={handleSubmit((d) => updateMutation.mutate(d))} noValidate className="mdt-space-y-4">
      <div className="mdt-space-y-2">
        <label htmlFor="acct-name" className="mdt-text-sm mdt-font-medium mdt-text-foreground">
          {t('fields.account_name')}
        </label>
        <input
          id="acct-name"
          type="text"
          className={cn(inputClasses, errors.account_name && 'mdt-border-destructive')}
          {...register('account_name')}
        />
        {errors.account_name && <p className="mdt-text-xs mdt-text-destructive">{t(errors.account_name.message ?? '')}</p>}
      </div>

      <div className="mdt-space-y-2">
        <label htmlFor="acct-tz" className="mdt-text-sm mdt-font-medium mdt-text-foreground">
          {t('fields.timezone')}
        </label>
        <input
          id="acct-tz"
          type="text"
          placeholder="Asia/Kolkata"
          className={cn(inputClasses, errors.timezone && 'mdt-border-destructive')}
          {...register('timezone')}
        />
        {errors.timezone && <p className="mdt-text-xs mdt-text-destructive">{t(errors.timezone.message ?? '')}</p>}
      </div>

      <div className="mdt-space-y-2">
        <label htmlFor="acct-df" className="mdt-text-sm mdt-font-medium mdt-text-foreground">
          {t('fields.date_format')}
        </label>
        <select id="acct-df" className={inputClasses} {...register('date_format')}>
          {DATE_FORMATS.map((df) => (
            <option key={df} value={df}>{df}</option>
          ))}
        </select>
      </div>

      {updateMutation.isError && (
        <p className="mdt-text-sm mdt-text-destructive" role="alert">{updateMutation.error?.message ?? t('errors.save_failed')}</p>
      )}
      {updateMutation.isSuccess && (
        <p className="mdt-text-sm mdt-text-green-600" role="status">{t('saved_successfully')}</p>
      )}

      <button
        type="submit"
        disabled={updateMutation.isPending}
        className={cn(
          'mdt-rounded-md mdt-bg-primary mdt-px-4 mdt-py-2 mdt-text-sm mdt-font-medium mdt-text-primary-foreground',
          'hover:mdt-bg-primary/90 disabled:mdt-pointer-events-none disabled:mdt-opacity-50',
        )}
      >
        {updateMutation.isPending ? t('status.saving') : t('actions.save')}
      </button>
    </form>
  );
});

AccountInfoForm.displayName = 'AccountInfoForm';
export { AccountInfoForm };
