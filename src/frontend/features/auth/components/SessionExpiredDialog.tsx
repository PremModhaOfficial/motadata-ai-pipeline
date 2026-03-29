// [traces-to: FE-FND-01.1]
import React, { forwardRef } from 'react';
import { useTranslation } from 'react-i18next';
import { cn } from '@/utils/cn';

export interface SessionExpiredDialogProps extends React.HTMLAttributes<HTMLDivElement> {
  /** Whether the dialog is open */
  open?: boolean;
  /** Callback when user chooses to sign in again */
  onSignIn?: () => void;
  /** Callback when dialog is dismissed */
  onDismiss?: () => void;
}

const SessionExpiredDialog = forwardRef<HTMLDivElement, SessionExpiredDialogProps>(
  ({ className, open: _open, onSignIn: _onSignIn, onDismiss: _onDismiss, ...props }, ref) => {
    const { t } = useTranslation('auth');

    // TODO: Wire with Dialog from library when implementing US-FND-01.1.06
    return (
      <div
        ref={ref}
        className={cn('mdt-hidden', className)}
        role="dialog"
        aria-modal="true"
        aria-label={t('session_expired_title', 'Session expired')}
        {...props}
      >
        <p className="mdt-text-sm mdt-text-muted-foreground">
          {t('session_expired_message', 'Your session has expired. Please sign in again.')}
        </p>
      </div>
    );
  },
);

SessionExpiredDialog.displayName = 'SessionExpiredDialog';

export { SessionExpiredDialog };
