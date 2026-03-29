// [traces-to: FE-FND-01.1]
import React, { forwardRef } from 'react';
import { useTranslation } from 'react-i18next';
import { cn } from '@/utils/cn';

export interface SignInFormProps extends React.HTMLAttributes<HTMLFormElement> {
  /** Callback when form is submitted — wired per-story */
  onSubmit?: (e: React.FormEvent<HTMLFormElement>) => void;
  /** Whether submission is in progress */
  isSubmitting?: boolean;
}

const SignInForm = forwardRef<HTMLFormElement, SignInFormProps>(
  ({ className, onSubmit, isSubmitting: _isSubmitting, ...props }, ref) => {
    const { t } = useTranslation('auth');

    return (
      <form
        ref={ref}
        className={cn('mdt-space-y-4', className)}
        onSubmit={onSubmit}
        aria-label={t('sign_in_form_label', 'Sign in form')}
        noValidate
        {...props}
      >
        {/* TODO: Wire email input with react-hook-form + signInSchema */}
        <div className="mdt-space-y-2">
          <div className="mdt-text-sm mdt-font-medium mdt-text-foreground">
            {t('email_label', 'Email')}
          </div>
          <div
            className="mdt-h-10 mdt-rounded-md mdt-border mdt-border-input mdt-bg-background mdt-px-3"
            aria-label={t('email_placeholder', 'Email input placeholder')}
          />
        </div>

        {/* TODO: Wire password input with react-hook-form + signInSchema */}
        <div className="mdt-space-y-2">
          <div className="mdt-text-sm mdt-font-medium mdt-text-foreground">
            {t('password_label', 'Password')}
          </div>
          <div
            className="mdt-h-10 mdt-rounded-md mdt-border mdt-border-input mdt-bg-background mdt-px-3"
            aria-label={t('password_placeholder', 'Password input placeholder')}
          />
        </div>

        {/* TODO: Wire submit button */}
        <div
          className="mdt-flex mdt-h-10 mdt-items-center mdt-justify-center mdt-rounded-md mdt-bg-primary mdt-text-primary-foreground"
          role="button"
          tabIndex={0}
          aria-label={t('sign_in_button', 'Sign in')}
        >
          {t('sign_in_button', 'Sign in')}
        </div>
      </form>
    );
  },
);

SignInForm.displayName = 'SignInForm';

export { SignInForm };
