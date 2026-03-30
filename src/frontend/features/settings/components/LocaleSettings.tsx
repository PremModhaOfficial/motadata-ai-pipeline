// [traces-to: EP-FND-07]
import { forwardRef } from 'react';
import { useForm } from 'react-hook-form';
import { zodResolver } from '@hookform/resolvers/zod';
import { useTranslation } from 'react-i18next';
import { useQueryClient } from '@tanstack/react-query';
import { cn } from '@/utils/cn';
import { Skeleton } from '@/components/common/Skeleton';
import { useAccountSettings, useUpdateAccountSettings, settingsKeys } from '../services/settings-hooks';
import { localeSchema, type LocaleFormValues } from '../types';

const inputClasses = [
  'mdt-w-full mdt-rounded-md mdt-border mdt-border-input mdt-bg-background mdt-px-3 mdt-py-2 mdt-text-sm mdt-text-foreground',
  'placeholder:mdt-text-muted-foreground focus:mdt-outline-none focus:mdt-ring-2 focus:mdt-ring-ring',
].join(' ');

const LANGUAGES = [
  { value: 'en', label: 'English' },
  { value: 'hi', label: 'Hindi' },
];

const NUMBER_FORMATS = ['1,234.56', '1.234,56', '1 234,56'];
const CURRENCIES = ['USD', 'EUR', 'GBP', 'INR', 'JPY'];

const LocaleSettings = forwardRef<HTMLFormElement>(function LocaleSettings(_props, ref) {
  const { t } = useTranslation('settings');
  const queryClient = useQueryClient();
  const { data: settings, isLoading } = useAccountSettings();

  const {
    register,
    handleSubmit,
    formState: { errors },
  } = useForm<LocaleFormValues>({
    resolver: zodResolver(localeSchema),
    values: settings
      ? {
          language: settings.language as 'en' | 'hi',
          number_format: settings.number_format,
          currency: settings.currency,
        }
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
    <form
      ref={ref}
      onSubmit={handleSubmit((d) =>
        updateMutation.mutate({ account_name: settings?.account_name ?? '', timezone: settings?.timezone ?? '', date_format: settings?.date_format ?? '', ...d } as never)
      )}
      noValidate
      className="mdt-space-y-4"
    >
      <div className="mdt-space-y-2">
        <label htmlFor="locale-lang" className="mdt-text-sm mdt-font-medium mdt-text-foreground">
          {t('fields.language')}
        </label>
        <select
          id="locale-lang"
          className={cn(inputClasses, errors.language && 'mdt-border-destructive')}
          {...register('language')}
        >
          {LANGUAGES.map((l) => (
            <option key={l.value} value={l.value}>{l.label}</option>
          ))}
        </select>
        {errors.language && <p className="mdt-text-xs mdt-text-destructive">{t(errors.language.message ?? '')}</p>}
      </div>

      <div className="mdt-space-y-2">
        <label htmlFor="locale-numfmt" className="mdt-text-sm mdt-font-medium mdt-text-foreground">
          {t('locale_number_format')}
        </label>
        <select id="locale-numfmt" className={inputClasses} {...register('number_format')}>
          {NUMBER_FORMATS.map((nf) => (
            <option key={nf} value={nf}>{nf}</option>
          ))}
        </select>
      </div>

      <div className="mdt-space-y-2">
        <label htmlFor="locale-currency" className="mdt-text-sm mdt-font-medium mdt-text-foreground">
          {t('locale_currency')}
        </label>
        <select id="locale-currency" className={inputClasses} {...register('currency')}>
          {CURRENCIES.map((c) => (
            <option key={c} value={c}>{c}</option>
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
        {updateMutation.isPending ? t('status.saving') : t('actions.save_locale')}
      </button>
    </form>
  );
});

LocaleSettings.displayName = 'LocaleSettings';
export { LocaleSettings };
