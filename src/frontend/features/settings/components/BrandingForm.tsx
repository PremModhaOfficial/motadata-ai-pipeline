// [traces-to: EP-FND-07]
import { forwardRef } from 'react';
import { useForm } from 'react-hook-form';
import { zodResolver } from '@hookform/resolvers/zod';
import { useTranslation } from 'react-i18next';
import { useQueryClient } from '@tanstack/react-query';
import { cn } from '@/utils/cn';
import { Skeleton } from '@/components/common/Skeleton';
import { useBranding, useUpdateBranding, settingsKeys } from '../services/settings-hooks';
import { brandingSchema, type BrandingFormValues } from '../types';

const inputClasses = [
  'mdt-w-full mdt-rounded-md mdt-border mdt-border-input mdt-bg-background mdt-px-3 mdt-py-2 mdt-text-sm mdt-text-foreground',
  'placeholder:mdt-text-muted-foreground focus:mdt-outline-none focus:mdt-ring-2 focus:mdt-ring-ring',
].join(' ');

const BrandingForm = forwardRef<HTMLFormElement>(function BrandingForm(_props, ref) {
  const { t } = useTranslation('settings');
  const queryClient = useQueryClient();
  const { data: branding, isLoading } = useBranding();

  const {
    register,
    handleSubmit,
    formState: { errors },
  } = useForm<BrandingFormValues>({
    resolver: zodResolver(brandingSchema),
    values: branding
      ? { primary_color: branding.primary_color, accent_color: branding.accent_color }
      : undefined,
  });

  const updateMutation = useUpdateBranding({
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: settingsKeys.branding() });
    },
  });

  if (isLoading) {
    return (
      <div className="mdt-space-y-4" aria-busy="true">
        <Skeleton className="mdt-h-10 mdt-w-full" />
        <Skeleton className="mdt-h-10 mdt-w-full" />
      </div>
    );
  }

  return (
    <form ref={ref} onSubmit={handleSubmit((d) => updateMutation.mutate(d))} noValidate className="mdt-space-y-4">
      <div className="mdt-space-y-2">
        <label htmlFor="brand-primary" className="mdt-text-sm mdt-font-medium mdt-text-foreground">
          {t('fields.primary_color')}
        </label>
        <div className="mdt-flex mdt-items-center mdt-gap-2">
          <input
            id="brand-primary"
            type="color"
            className="mdt-h-10 mdt-w-10 mdt-cursor-pointer mdt-rounded mdt-border mdt-border-input"
            {...register('primary_color')}
          />
          <input
            type="text"
            className={cn(inputClasses, 'mdt-w-32', errors.primary_color && 'mdt-border-destructive')}
            maxLength={7}
            {...register('primary_color')}
          />
        </div>
        {errors.primary_color && <p className="mdt-text-xs mdt-text-destructive">{t(errors.primary_color.message ?? '')}</p>}
      </div>

      <div className="mdt-space-y-2">
        <label htmlFor="brand-accent" className="mdt-text-sm mdt-font-medium mdt-text-foreground">
          {t('branding_accent_color')}
        </label>
        <div className="mdt-flex mdt-items-center mdt-gap-2">
          <input
            id="brand-accent"
            type="color"
            className="mdt-h-10 mdt-w-10 mdt-cursor-pointer mdt-rounded mdt-border mdt-border-input"
            {...register('accent_color')}
          />
          <input
            type="text"
            className={cn(inputClasses, 'mdt-w-32', errors.accent_color && 'mdt-border-destructive')}
            maxLength={7}
            {...register('accent_color')}
          />
        </div>
        {errors.accent_color && <p className="mdt-text-xs mdt-text-destructive">{t(errors.accent_color.message ?? '')}</p>}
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
        {updateMutation.isPending ? t('status.saving') : t('actions.save_branding')}
      </button>
    </form>
  );
});

BrandingForm.displayName = 'BrandingForm';
export { BrandingForm };
