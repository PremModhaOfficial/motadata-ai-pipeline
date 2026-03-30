// [traces-to: FE-FND-01.2]
import React, { forwardRef } from 'react';
import { useTranslation } from 'react-i18next';
import { cn } from '@/utils/cn';

export interface PasswordResetFormProps extends React.HTMLAttributes<HTMLFormElement> {
  onSubmit?: (e: React.FormEvent<HTMLFormElement>) => void;
  isSubmitting?: boolean;
}

const PasswordResetForm = forwardRef<HTMLFormElement, PasswordResetFormProps>(
  ({ className, onSubmit, isSubmitting: _isSubmitting, ...props }, ref) => {
    const { t } = useTranslation('auth');

    return (
      <form
        ref={ref}
        className={cn('mdt-space-y-4', className)}
        onSubmit={onSubmit}
        aria-label={t('password_reset_form_label', 'Password reset form')}
        noValidate
        {...props}
      >
        {/* TODO: Wire email input with react-hook-form + passwordResetSchema */}
        <div className="mdt-space-y-2">
          <div className="mdt-text-sm mdt-font-medium mdt-text-foreground">
            {t('email_label', 'Email')}
          </div>
          <div className="mdt-h-10 mdt-rounded-md mdt-border mdt-border-input mdt-bg-background mdt-px-3" />
        </div>

        <div
          className="mdt-flex mdt-h-10 mdt-items-center mdt-justify-center mdt-rounded-md mdt-bg-primary mdt-text-primary-foreground"
          role="button"
          tabIndex={0}
          aria-label={t('reset_password_button', 'Reset password')}
        >
          {t('reset_password_button', 'Reset password')}
        </div>
      </form>
    );
  },
);

PasswordResetForm.displayName = 'PasswordResetForm';

export { PasswordResetForm };
