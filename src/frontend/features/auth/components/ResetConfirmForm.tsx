// [traces-to: FE-FND-01.2]
import React, { forwardRef } from 'react';
import { useTranslation } from 'react-i18next';
import { cn } from '@/utils/cn';

export interface ResetConfirmFormProps extends React.HTMLAttributes<HTMLFormElement> {
  onSubmit?: (e: React.FormEvent<HTMLFormElement>) => void;
  isSubmitting?: boolean;
  /** Reset token from URL */
  token?: string;
}

const ResetConfirmForm = forwardRef<HTMLFormElement, ResetConfirmFormProps>(
  ({ className, onSubmit, isSubmitting: _isSubmitting, token: _token, ...props }, ref) => {
    const { t } = useTranslation('auth');

    return (
      <form
        ref={ref}
        className={cn('mdt-space-y-4', className)}
        onSubmit={onSubmit}
        aria-label={t('reset_confirm_form_label', 'Set new password form')}
        noValidate
        {...props}
      >
        {/* TODO: Wire password + confirm_password with react-hook-form + resetConfirmSchema */}
        <div className="mdt-space-y-2">
          <div className="mdt-text-sm mdt-font-medium mdt-text-foreground">
            {t('new_password_label', 'New password')}
          </div>
          <div className="mdt-h-10 mdt-rounded-md mdt-border mdt-border-input mdt-bg-background mdt-px-3" />
        </div>

        <div className="mdt-space-y-2">
          <div className="mdt-text-sm mdt-font-medium mdt-text-foreground">
            {t('confirm_password_label', 'Confirm password')}
          </div>
          <div className="mdt-h-10 mdt-rounded-md mdt-border mdt-border-input mdt-bg-background mdt-px-3" />
        </div>

        <div
          className="mdt-flex mdt-h-10 mdt-items-center mdt-justify-center mdt-rounded-md mdt-bg-primary mdt-text-primary-foreground"
          role="button"
          tabIndex={0}
          aria-label={t('set_password_button', 'Set new password')}
        >
          {t('set_password_button', 'Set new password')}
        </div>
      </form>
    );
  },
);

ResetConfirmForm.displayName = 'ResetConfirmForm';

export { ResetConfirmForm };
