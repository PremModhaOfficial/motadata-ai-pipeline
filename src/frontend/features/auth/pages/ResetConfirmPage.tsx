// [traces-to: FE-FND-01.2]
import React, { useState } from 'react';
import { useForm } from 'react-hook-form';
import { zodResolver } from '@hookform/resolvers/zod';
import { useNavigate, useSearchParams } from 'react-router-dom';
import { useTranslation } from 'react-i18next';
import { cn } from '@/utils/cn';
import { usePasswordResetConfirm } from '../services/auth-api';
import { resetConfirmSchema, type ResetConfirmFormValues } from '../types';

function ResetConfirmPage(): React.JSX.Element {
  const { t } = useTranslation('auth');
  const navigate = useNavigate();
  const [searchParams] = useSearchParams();
  const token = searchParams.get('token') ?? '';
  const [serverError, setServerError] = useState<string | null>(null);

  const {
    register,
    handleSubmit,
    formState: { errors, isSubmitting },
  } = useForm<ResetConfirmFormValues>({
    resolver: zodResolver(resetConfirmSchema),
    defaultValues: { password: '', confirm_password: '' },
  });

  const confirmMutation = usePasswordResetConfirm();

  const onSubmit = (values: ResetConfirmFormValues) => {
    setServerError(null);
    confirmMutation.mutate(
      { token, new_password: values.password, confirm_password: values.confirm_password },
      {
        onSuccess: () => {
          navigate('/sign-in');
        },
        onError: (error) => {
          setServerError(error.message ?? t('errors.reset_confirm_failed'));
        },
      },
    );
  };

  if (!token) {
    return (
      <div className="mdt-w-full mdt-max-w-sm mdt-text-center">
        <p className="mdt-text-sm mdt-text-destructive">
          {t('reset_confirm.invalid_token')}
        </p>
      </div>
    );
  }

  return (
    <div className="mdt-w-full mdt-max-w-sm mdt-space-y-6">
      <div className="mdt-text-center">
        <h1 className="mdt-text-2xl mdt-font-bold mdt-text-foreground">
          {t('reset_confirm.title')}
        </h1>
        <p className="mdt-mt-2 mdt-text-sm mdt-text-muted-foreground">
          {t('reset_confirm.subtitle')}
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
          <label htmlFor="password" className="mdt-text-sm mdt-font-medium mdt-text-foreground">
            {t('fields.new_password')}
          </label>
          <input
            id="password"
            type="password"
            autoComplete="new-password"
            aria-invalid={Boolean(errors.password)}
            aria-describedby={errors.password ? 'password-error' : undefined}
            className={cn(
              'mdt-w-full mdt-rounded-md mdt-border mdt-border-input mdt-bg-background mdt-px-3 mdt-py-2 mdt-text-sm mdt-text-foreground',
              'placeholder:mdt-text-muted-foreground focus:mdt-outline-none focus:mdt-ring-2 focus:mdt-ring-ring',
              errors.password && 'mdt-border-destructive',
            )}
            placeholder={t('placeholders.new_password')}
            {...register('password')}
          />
          {errors.password && (
            <p id="password-error" className="mdt-text-xs mdt-text-destructive">
              {t(errors.password.message ?? 'errors.password_invalid')}
            </p>
          )}
        </div>

        <div className="mdt-space-y-2">
          <label htmlFor="confirm_password" className="mdt-text-sm mdt-font-medium mdt-text-foreground">
            {t('fields.confirm_password')}
          </label>
          <input
            id="confirm_password"
            type="password"
            autoComplete="new-password"
            aria-invalid={Boolean(errors.confirm_password)}
            aria-describedby={errors.confirm_password ? 'confirm-error' : undefined}
            className={cn(
              'mdt-w-full mdt-rounded-md mdt-border mdt-border-input mdt-bg-background mdt-px-3 mdt-py-2 mdt-text-sm mdt-text-foreground',
              'placeholder:mdt-text-muted-foreground focus:mdt-outline-none focus:mdt-ring-2 focus:mdt-ring-ring',
              errors.confirm_password && 'mdt-border-destructive',
            )}
            placeholder={t('placeholders.confirm_password')}
            {...register('confirm_password')}
          />
          {errors.confirm_password && (
            <p id="confirm-error" className="mdt-text-xs mdt-text-destructive">
              {t(errors.confirm_password.message ?? 'errors.passwords_mismatch')}
            </p>
          )}
        </div>

        <button
          type="submit"
          disabled={isSubmitting || confirmMutation.isPending}
          className={cn(
            'mdt-w-full mdt-rounded-md mdt-bg-primary mdt-px-4 mdt-py-2 mdt-text-sm mdt-font-medium mdt-text-primary-foreground',
            'hover:mdt-bg-primary/90 focus:mdt-outline-none focus:mdt-ring-2 focus:mdt-ring-ring',
            'disabled:mdt-pointer-events-none disabled:mdt-opacity-50',
          )}
        >
          {confirmMutation.isPending ? t('status.saving') : t('reset_confirm.submit')}
        </button>
      </form>
    </div>
  );
}

ResetConfirmPage.displayName = 'ResetConfirmPage';

export default ResetConfirmPage;
