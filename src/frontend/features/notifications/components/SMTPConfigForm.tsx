// [traces-to: EP-FND-06]
import { forwardRef } from 'react';
import { useForm } from 'react-hook-form';
import { zodResolver } from '@hookform/resolvers/zod';
import { useTranslation } from 'react-i18next';
import { useQueryClient } from '@tanstack/react-query';
import { cn } from '@/utils/cn';
import { useSMTPConfig, useUpdateSMTPConfig, notificationKeys } from '../services/notification-hooks';
import { smtpConfigSchema, type SMTPConfigFormValues } from '../types';
import { Skeleton } from '@/components/common/Skeleton';

const inputClasses = [
  'mdt-w-full mdt-rounded-md mdt-border mdt-border-input mdt-bg-background mdt-px-3 mdt-py-2 mdt-text-sm mdt-text-foreground',
  'placeholder:mdt-text-muted-foreground focus:mdt-outline-none focus:mdt-ring-2 focus:mdt-ring-ring',
].join(' ');

const SMTPConfigForm = forwardRef<HTMLFormElement>(function SMTPConfigForm(_props, ref) {
  const { t } = useTranslation('notifications');
  const queryClient = useQueryClient();
  const { data: config, isLoading } = useSMTPConfig();

  const {
    register,
    handleSubmit,
    formState: { errors, isSubmitting },
  } = useForm<SMTPConfigFormValues>({
    resolver: zodResolver(smtpConfigSchema),
    values: config
      ? {
          host: config.host,
          port: config.port,
          username: config.username,
          password: config.password,
          sender_email: config.sender_email,
          sender_name: config.sender_name,
          use_tls: config.use_tls,
          enabled: config.enabled,
        }
      : undefined,
  });

  const updateMutation = useUpdateSMTPConfig({
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: notificationKeys.smtp() });
    },
  });

  const onSubmit = (values: SMTPConfigFormValues) => {
    updateMutation.mutate(values);
  };

  if (isLoading) {
    return (
      <div className="mdt-space-y-4" aria-busy="true">
        {Array.from({ length: 4 }).map((_, i) => (
          <Skeleton key={i} className="mdt-h-10 mdt-w-full" />
        ))}
      </div>
    );
  }

  return (
    <form ref={ref} onSubmit={handleSubmit(onSubmit)} noValidate className="mdt-space-y-4">
      <div className="mdt-grid mdt-grid-cols-1 mdt-gap-4 md:mdt-grid-cols-2">
        <div className="mdt-space-y-2">
          <label htmlFor="smtp-host" className="mdt-text-sm mdt-font-medium mdt-text-foreground">
            {t('smtp.host')}
          </label>
          <input
            id="smtp-host"
            type="text"
            placeholder="smtp.example.com"
            className={cn(inputClasses, errors.host && 'mdt-border-destructive')}
            {...register('host')}
          />
          {errors.host && <p className="mdt-text-xs mdt-text-destructive">{t(errors.host.message ?? '')}</p>}
        </div>
        <div className="mdt-space-y-2">
          <label htmlFor="smtp-port" className="mdt-text-sm mdt-font-medium mdt-text-foreground">
            {t('smtp.port')}
          </label>
          <input
            id="smtp-port"
            type="number"
            placeholder="587"
            className={cn(inputClasses, errors.port && 'mdt-border-destructive')}
            {...register('port')}
          />
          {errors.port && <p className="mdt-text-xs mdt-text-destructive">{t(errors.port.message ?? '')}</p>}
        </div>
      </div>

      <div className="mdt-grid mdt-grid-cols-1 mdt-gap-4 md:mdt-grid-cols-2">
        <div className="mdt-space-y-2">
          <label htmlFor="smtp-username" className="mdt-text-sm mdt-font-medium mdt-text-foreground">
            {t('smtp.username')}
          </label>
          <input
            id="smtp-username"
            type="text"
            className={cn(inputClasses, errors.username && 'mdt-border-destructive')}
            {...register('username')}
          />
          {errors.username && <p className="mdt-text-xs mdt-text-destructive">{t(errors.username.message ?? '')}</p>}
        </div>
        <div className="mdt-space-y-2">
          <label htmlFor="smtp-password" className="mdt-text-sm mdt-font-medium mdt-text-foreground">
            {t('smtp.password')}
          </label>
          <input
            id="smtp-password"
            type="password"
            autoComplete="off"
            className={cn(inputClasses, errors.password && 'mdt-border-destructive')}
            {...register('password')}
          />
          {errors.password && <p className="mdt-text-xs mdt-text-destructive">{t(errors.password.message ?? '')}</p>}
        </div>
      </div>

      <div className="mdt-grid mdt-grid-cols-1 mdt-gap-4 md:mdt-grid-cols-2">
        <div className="mdt-space-y-2">
          <label htmlFor="smtp-sender-email" className="mdt-text-sm mdt-font-medium mdt-text-foreground">
            {t('smtp.sender_email')}
          </label>
          <input
            id="smtp-sender-email"
            type="email"
            className={cn(inputClasses, errors.sender_email && 'mdt-border-destructive')}
            {...register('sender_email')}
          />
          {errors.sender_email && <p className="mdt-text-xs mdt-text-destructive">{t(errors.sender_email.message ?? '')}</p>}
        </div>
        <div className="mdt-space-y-2">
          <label htmlFor="smtp-sender-name" className="mdt-text-sm mdt-font-medium mdt-text-foreground">
            {t('smtp.sender_name')}
          </label>
          <input
            id="smtp-sender-name"
            type="text"
            className={cn(inputClasses, errors.sender_name && 'mdt-border-destructive')}
            {...register('sender_name')}
          />
          {errors.sender_name && <p className="mdt-text-xs mdt-text-destructive">{t(errors.sender_name.message ?? '')}</p>}
        </div>
      </div>

      <div className="mdt-flex mdt-items-center mdt-gap-6">
        <label className="mdt-flex mdt-items-center mdt-gap-2 mdt-text-sm mdt-text-foreground">
          <input type="checkbox" className="mdt-rounded mdt-border-input" {...register('use_tls')} />
          {t('smtp.use_tls')}
        </label>
        <label className="mdt-flex mdt-items-center mdt-gap-2 mdt-text-sm mdt-text-foreground">
          <input type="checkbox" className="mdt-rounded mdt-border-input" {...register('enabled')} />
          {t('smtp.enabled')}
        </label>
      </div>

      {updateMutation.isError && (
        <p className="mdt-text-sm mdt-text-destructive" role="alert">
          {updateMutation.error?.message ?? t('errors.save_failed')}
        </p>
      )}
      {updateMutation.isSuccess && (
        <p className="mdt-text-sm mdt-text-green-600" role="status">{t('smtp.saved')}</p>
      )}

      <button
        type="submit"
        disabled={isSubmitting || updateMutation.isPending}
        className={cn(
          'mdt-rounded-md mdt-bg-primary mdt-px-4 mdt-py-2 mdt-text-sm mdt-font-medium mdt-text-primary-foreground',
          'hover:mdt-bg-primary/90 disabled:mdt-pointer-events-none disabled:mdt-opacity-50',
        )}
      >
        {updateMutation.isPending ? t('status.saving') : t('smtp.save')}
      </button>
    </form>
  );
});

SMTPConfigForm.displayName = 'SMTPConfigForm';
export { SMTPConfigForm };
