// [traces-to: FE-FND-01.1]
import React, { useState } from 'react';
import { useForm } from 'react-hook-form';
import { zodResolver } from '@hookform/resolvers/zod';
import { useNavigate, Link } from 'react-router-dom';
import { useTranslation } from 'react-i18next';
import { useDispatch } from 'react-redux';
import { cn } from '@/utils/cn';
import { useSignIn } from '../services/auth-api';
import { signInSchema, type SignInFormValues } from '../types';
import { setAccessToken } from '@/services/api-client';
import { setAuthUser } from '@/store/slices/authSlice';

function SignInPage(): React.JSX.Element {
  const { t } = useTranslation('auth');
  const navigate = useNavigate();
  const dispatch = useDispatch();
  const [serverError, setServerError] = useState<string | null>(null);

  const {
    register,
    handleSubmit,
    formState: { errors, isSubmitting },
  } = useForm<SignInFormValues>({
    resolver: zodResolver(signInSchema),
    defaultValues: { email: '', password: '' },
  });

  const signInMutation = useSignIn();

  const onSubmit = (values: SignInFormValues) => {
    setServerError(null);
    signInMutation.mutate(values, {
      onSuccess: (data) => {
        setAccessToken(data.access_token);
        dispatch(setAuthUser(data.user));
        navigate('/');
      },
      onError: (error) => {
        setServerError(error.message ?? t('errors.invalid_credentials'));
      },
    });
  };

  return (
    <div className="mdt-w-full mdt-max-w-sm mdt-space-y-6">
      <div className="mdt-text-center">
        <h1 className="mdt-text-2xl mdt-font-bold mdt-text-foreground">
          {t('sign_in.title')}
        </h1>
        <p className="mdt-mt-2 mdt-text-sm mdt-text-muted-foreground">
          {t('sign_in.subtitle')}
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

        <div className="mdt-space-y-2">
          <label htmlFor="password" className="mdt-text-sm mdt-font-medium mdt-text-foreground">
            {t('fields.password')}
          </label>
          <input
            id="password"
            type="password"
            autoComplete="current-password"
            aria-invalid={Boolean(errors.password)}
            aria-describedby={errors.password ? 'password-error' : undefined}
            className={cn(
              'mdt-w-full mdt-rounded-md mdt-border mdt-border-input mdt-bg-background mdt-px-3 mdt-py-2 mdt-text-sm mdt-text-foreground',
              'placeholder:mdt-text-muted-foreground focus:mdt-outline-none focus:mdt-ring-2 focus:mdt-ring-ring',
              errors.password && 'mdt-border-destructive',
            )}
            placeholder={t('placeholders.password')}
            {...register('password')}
          />
          {errors.password && (
            <p id="password-error" className="mdt-text-xs mdt-text-destructive">
              {t(errors.password.message ?? 'errors.password_required')}
            </p>
          )}
        </div>

        <button
          type="submit"
          disabled={isSubmitting || signInMutation.isPending}
          className={cn(
            'mdt-w-full mdt-rounded-md mdt-bg-primary mdt-px-4 mdt-py-2 mdt-text-sm mdt-font-medium mdt-text-primary-foreground',
            'hover:mdt-bg-primary/90 focus:mdt-outline-none focus:mdt-ring-2 focus:mdt-ring-ring',
            'disabled:mdt-pointer-events-none disabled:mdt-opacity-50',
          )}
        >
          {signInMutation.isPending ? t('status.signing_in') : t('sign_in.submit')}
        </button>
      </form>

      <p className="mdt-text-center mdt-text-sm mdt-text-muted-foreground">
        <Link
          to="/password-reset"
          className="mdt-font-medium mdt-text-primary hover:mdt-underline"
        >
          {t('sign_in.forgot_password')}
        </Link>
      </p>
    </div>
  );
}

SignInPage.displayName = 'SignInPage';

export default SignInPage;
