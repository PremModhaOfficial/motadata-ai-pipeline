// [traces-to: FE-FND-01.2]
import React, { useState } from 'react';
import { useForm } from 'react-hook-form';
import { zodResolver } from '@hookform/resolvers/zod';
import { Link } from 'react-router-dom';
import { useTranslation } from 'react-i18next';
import { cn } from '@/utils/cn';
import { usePasswordReset } from '../services/auth-api';
import { passwordResetSchema, type PasswordResetFormValues } from '../types';

function PasswordResetPage(): React.JSX.Element {
  const { t } = useTranslation('auth');
  const [submitted, setSubmitted] = useState(false);
  const [serverError, setServerError] = useState<string | null>(null);

  const {
    register,
    handleSubmit,
    formState: { errors, isSubmitting },
  } = useForm<PasswordResetFormValues>({
    resolver: zodResolver(passwordResetSchema),
    defaultValues: { email: '' },
  });

  const resetMutation = usePasswordReset();

  const onSubmit = (values: PasswordResetFormValues) => {
    setServerError(null);
    resetMutation.mutate(values, {
      onSuccess: () => {
        setSubmitted(true);
      },
      onError: (error) => {
        setServerError(error.message ?? t('errors.reset_failed'));
      },
    });
  };

  if (submitted) {
    return (
      <div className="mdt-w-full mdt-max-w-sm mdt-space-y-6 mdt-text-center">
        <div className="mdt-rounded-md mdt-border mdt-border-border mdt-bg-background mdt-p-6">
          <h1 className="mdt-text-xl mdt-font-bold mdt-text-foreground">
            {t('password_reset.success_title')}
          </h1>
          <p className="mdt-mt-3 mdt-text-sm mdt-text-muted-foreground">
            {t('password_reset.success_message')}
          </p>
        </div>
        <Link
          to="/sign-in"
          className="mdt-inline-block mdt-text-sm mdt-font-medium mdt-text-primary hover:mdt-underline"
        >
          {t('password_reset.back_to_sign_in')}
        </Link>
      </div>
    );
  }

  return (
    <div className="mdt-w-full mdt-max-w-sm mdt-space-y-6">
      <div className="mdt-text-center">
        <h1 className="mdt-text-2xl mdt-font-bold mdt-text-foreground">
          {t('password_reset.title')}
        </h1>
        <p className="mdt-mt-2 mdt-text-sm mdt-text-muted-foreground">
          {t('password_reset.subtitle')}
        </p>
      </div>

      {serverError && (
        <div
          role="alert"
          className="mdt-rounded-md mdt-border mdt-border-destructive/50 mdt-bg-destructive/10 mdt-p-3 mdt-text-sm mdt-text-destructive"
        >
          {serverError}
        </div>
      )}

      <form onSubmit={handleSubmit(onSubmit)} noValidate className="mdt-space-y-4">
        <div className="mdt-space-y-2">
          <label htmlFor="email" className="mdt-text-sm mdt-font-medium mdt-text-foreground">
            {t('fields.email')}
          </label>
          <input
            id="email"
            type="email"
            autoComplete="email"
            aria-invalid={Boolean(errors.email)}
            aria-describedby={errors.email ? 'email-error' : undefined}
            className={cn(
              'mdt-w-full mdt-rounded-md mdt-border mdt-border-input mdt-bg-background mdt-px-3 mdt-py-2 mdt-text-sm mdt-text-foreground',
              'placeholder:mdt-text-muted-foreground focus:mdt-outline-none focus:mdt-ring-2 focus:mdt-ring-ring',
              errors.email && 'mdt-border-destructive',
            )}
            placeholder={t('placeholders.email')}
            {...register('email')}
          />
          {errors.email && (
            <p id="email-error" className="mdt-text-xs mdt-text-destructive">
              {t(errors.email.message ?? 'errors.email_invalid')}
            </p>
          )}
        </div>

        <button
          type="submit"
          disabled={isSubmitting || resetMutation.isPending}
          className={cn(
            'mdt-w-full mdt-rounded-md mdt-bg-primary mdt-px-4 mdt-py-2 mdt-text-sm mdt-font-medium mdt-text-primary-foreground',
            'hover:mdt-bg-primary/90 focus:mdt-outline-none focus:mdt-ring-2 focus:mdt-ring-ring',
            'disabled:mdt-pointer-events-none disabled:mdt-opacity-50',
          )}
        >
          {resetMutation.isPending ? t('status.sending') : t('password_reset.submit')}
        </button>
      </form>

      <p className="mdt-text-center mdt-text-sm mdt-text-muted-foreground">
        <Link
          to="/sign-in"
          className="mdt-font-medium mdt-text-primary hover:mdt-underline"
        >
          {t('password_reset.back_to_sign_in')}
        </Link>
      </p>
    </div>
  );
}

PasswordResetPage.displayName = 'PasswordResetPage';

export default PasswordResetPage;
