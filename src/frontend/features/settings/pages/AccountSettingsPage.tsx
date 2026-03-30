// [traces-to: FE-FND-07.1, FE-FND-07.2]
import React, { useCallback, useRef } from 'react';
import { useTranslation } from 'react-i18next';
import { useForm } from 'react-hook-form';
import { zodResolver } from '@hookform/resolvers/zod';
import { useQueryClient } from '@tanstack/react-query';
import {
  useAccountSettings, useUpdateBranding, useUpdateLocale, useUploadLogo, accountKeys,
} from '@/features/account/services/account-api';
import { brandingFormSchema, localeFormSchema, type BrandingFormValues, type LocaleFormValues } from '@/features/account/types';
import { PageHeader } from '@/components/common/PageHeader';
import { Skeleton } from '@/components/common/Skeleton';
import { cn } from '@/utils/cn';

const LANGUAGES = [{ value: 'en', label: 'English' }, { value: 'hi', label: 'Hindi' }];
const DATE_FORMATS = ['DD/MM/YYYY', 'MM/DD/YYYY', 'YYYY-MM-DD'];

function AccountSettingsPage(): React.JSX.Element {
  const { t } = useTranslation('settings');
  const queryClient = useQueryClient();
  const fileRef = useRef<HTMLInputElement>(null);
  const { data: settings, isLoading, isError, error } = useAccountSettings();

  const invalidate = () => queryClient.invalidateQueries({ queryKey: accountKeys.settings() });
  const updateBranding = useUpdateBranding({ onSuccess: invalidate });
  const updateLocale = useUpdateLocale({ onSuccess: invalidate });
  const uploadLogo = useUploadLogo({ onSuccess: invalidate });

  const brandingForm = useForm<BrandingFormValues>({
    resolver: zodResolver(brandingFormSchema),
    values: settings ? { account_name: settings.branding.account_name, primary_color: settings.branding.primary_color } : undefined,
  });

  const localeForm = useForm<LocaleFormValues>({
    resolver: zodResolver(localeFormSchema),
    values: settings ? { timezone: settings.locale.timezone, date_format: settings.locale.date_format, language: settings.locale.language as 'en' | 'hi' } : undefined,
  });

  const handleLogoChange = useCallback((e: React.ChangeEvent<HTMLInputElement>) => {
    const file = e.target.files?.[0];
    if (file) uploadLogo.mutate(file);
  }, [uploadLogo]);

  const inputClass = cn(
    'mdt-mt-1 mdt-w-full mdt-rounded-md mdt-border mdt-border-input mdt-bg-background mdt-px-3 mdt-py-2',
    'mdt-text-sm focus:mdt-outline-none focus:mdt-ring-2 focus:mdt-ring-ring',
  );

  if (isLoading) {
    return (
      <div className="mdt-p-6 mdt-space-y-4" aria-busy="true">
        <Skeleton className="mdt-h-8 mdt-w-64" />
        <Skeleton className="mdt-h-60 mdt-w-full mdt-max-w-2xl" />
      </div>
    );
  }

  if (isError) {
    return (
      <div className="mdt-p-6">
        <PageHeader title={t('account.title')} />
        <p className="mdt-text-sm mdt-text-destructive" role="alert">{error?.message ?? t('errors.load_failed')}</p>
      </div>
    );
  }

  return (
    <div className="mdt-p-6">
      <PageHeader title={t('account.title')} description={t('account.description')} />
      <div className="mdt-max-w-2xl mdt-space-y-8">
        {/* Logo Upload */}
        <section className="mdt-rounded-md mdt-border mdt-border-border mdt-p-5">
          <h2 className="mdt-mb-3 mdt-text-base mdt-font-semibold mdt-text-foreground">{t('account.logo_heading')}</h2>
          <div className="mdt-flex mdt-items-center mdt-gap-4">
            {settings?.branding.logo_url ? (
              <img src={settings.branding.logo_url} alt={t('account.logo_alt')} className="mdt-h-16 mdt-w-16 mdt-rounded-md mdt-object-contain mdt-border mdt-border-border" />
            ) : (
              <div className="mdt-flex mdt-h-16 mdt-w-16 mdt-items-center mdt-justify-center mdt-rounded-md mdt-bg-muted mdt-text-xs mdt-text-muted-foreground">{t('account.no_logo')}</div>
            )}
            <div>
              <input ref={fileRef} type="file" accept="image/*" onChange={handleLogoChange} className="mdt-hidden" aria-label={t('account.upload_logo')} />
              <button type="button" onClick={() => fileRef.current?.click()} disabled={uploadLogo.isPending}
                className="mdt-rounded-md mdt-border mdt-border-border mdt-px-3 mdt-py-1.5 mdt-text-sm mdt-font-medium mdt-text-foreground hover:mdt-bg-accent disabled:mdt-opacity-50"
              >
                {uploadLogo.isPending ? t('status.uploading') : t('account.upload_logo')}
              </button>
            </div>
          </div>
        </section>

        {/* Branding */}
        <section className="mdt-rounded-md mdt-border mdt-border-border mdt-p-5">
          <h2 className="mdt-mb-4 mdt-text-base mdt-font-semibold mdt-text-foreground">{t('account.branding_heading')}</h2>
          <form onSubmit={brandingForm.handleSubmit((d) => updateBranding.mutate(d))} className="mdt-space-y-4">
            <div>
              <label htmlFor="acc-name" className="mdt-block mdt-text-sm mdt-font-medium mdt-text-foreground">{t('account.account_name')}</label>
              <input id="acc-name" {...brandingForm.register('account_name')} className={cn(inputClass, brandingForm.formState.errors.account_name && 'mdt-border-destructive')} />
              {brandingForm.formState.errors.account_name && <p className="mdt-mt-1 mdt-text-xs mdt-text-destructive">{t(brandingForm.formState.errors.account_name.message ?? '')}</p>}
            </div>
            <div>
              <label htmlFor="acc-color" className="mdt-block mdt-text-sm mdt-font-medium mdt-text-foreground">{t('account.primary_color')}</label>
              <div className="mdt-mt-1 mdt-flex mdt-items-center mdt-gap-2">
                <input id="acc-color" type="color" {...brandingForm.register('primary_color')} className="mdt-h-10 mdt-w-10 mdt-cursor-pointer mdt-rounded mdt-border mdt-border-input" />
                <input {...brandingForm.register('primary_color')} className={cn(inputClass, 'mdt-w-32')} maxLength={7} />
              </div>
              {brandingForm.formState.errors.primary_color && <p className="mdt-mt-1 mdt-text-xs mdt-text-destructive">{t(brandingForm.formState.errors.primary_color.message ?? '')}</p>}
            </div>
            <button type="submit" disabled={updateBranding.isPending}
              className="mdt-rounded-md mdt-bg-primary mdt-px-4 mdt-py-2 mdt-text-sm mdt-font-medium mdt-text-primary-foreground hover:mdt-bg-primary/90 disabled:mdt-opacity-50"
            >
              {updateBranding.isPending ? t('status.saving') : t('actions.save_branding')}
            </button>
          </form>
        </section>

        {/* Locale */}
        <section className="mdt-rounded-md mdt-border mdt-border-border mdt-p-5">
          <h2 className="mdt-mb-4 mdt-text-base mdt-font-semibold mdt-text-foreground">{t('account.locale_heading')}</h2>
          <form onSubmit={localeForm.handleSubmit((d) => updateLocale.mutate(d))} className="mdt-space-y-4">
            <div>
              <label htmlFor="loc-tz" className="mdt-block mdt-text-sm mdt-font-medium mdt-text-foreground">{t('account.timezone')}</label>
              <input id="loc-tz" {...localeForm.register('timezone')} placeholder="Asia/Kolkata" className={cn(inputClass, localeForm.formState.errors.timezone && 'mdt-border-destructive')} />
            </div>
            <div>
              <label htmlFor="loc-df" className="mdt-block mdt-text-sm mdt-font-medium mdt-text-foreground">{t('account.date_format')}</label>
              <select id="loc-df" {...localeForm.register('date_format')} className={inputClass}>
                {DATE_FORMATS.map((df) => <option key={df} value={df}>{df}</option>)}
              </select>
            </div>
            <div>
              <label htmlFor="loc-lang" className="mdt-block mdt-text-sm mdt-font-medium mdt-text-foreground">{t('account.language')}</label>
              <select id="loc-lang" {...localeForm.register('language')} className={inputClass}>
                {LANGUAGES.map((l) => <option key={l.value} value={l.value}>{l.label}</option>)}
              </select>
            </div>
            <button type="submit" disabled={updateLocale.isPending}
              className="mdt-rounded-md mdt-bg-primary mdt-px-4 mdt-py-2 mdt-text-sm mdt-font-medium mdt-text-primary-foreground hover:mdt-bg-primary/90 disabled:mdt-opacity-50"
            >
              {updateLocale.isPending ? t('status.saving') : t('actions.save_locale')}
            </button>
          </form>
        </section>
      </div>
    </div>
  );
}

AccountSettingsPage.displayName = 'AccountSettingsPage';
export default AccountSettingsPage;
