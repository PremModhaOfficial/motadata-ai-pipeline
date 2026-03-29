// [traces-to: ALL frontend features]
import React, { forwardRef } from 'react';
import { useTranslation } from 'react-i18next';
import { cn } from '@/utils/cn';

interface ConfirmDialogProps {
  open: boolean;
  title?: string;
  description?: string;
  confirmLabel?: string;
  cancelLabel?: string;
  onConfirm: () => void;
  onCancel: () => void;
  isLoading?: boolean;
  destructive?: boolean;
}

// NOTE: Uses native <dialog> until library Dialog component is confirmed available.
// ASSUMPTION pending library-sop confirmation — will migrate to library Dialog when
// feature agents confirm the component interface.
const ConfirmDialog = forwardRef<HTMLDialogElement, ConfirmDialogProps>(
  (
    { open, title, description, confirmLabel, cancelLabel, onConfirm, onCancel, isLoading, destructive },
    ref,
  ) => {
    const { t } = useTranslation();

    if (!open) return null;

    return (
      <div
        role="dialog"
        aria-modal="true"
        aria-labelledby="confirm-dialog-title"
        aria-describedby="confirm-dialog-desc"
        className="mdt-fixed mdt-inset-0 mdt-z-50 mdt-flex mdt-items-center mdt-justify-center"
      >
        <div
          className="mdt-fixed mdt-inset-0 mdt-bg-background/80 mdt-backdrop-blur-sm"
          onClick={onCancel}
          aria-hidden="true"
        />
        <div
          ref={ref as React.RefObject<HTMLDivElement>}
          className={cn(
            'mdt-relative mdt-z-50 mdt-w-full mdt-max-w-md mdt-rounded-lg',
            'mdt-border mdt-border-border mdt-bg-background mdt-p-6 mdt-shadow-lg',
          )}
        >
          <h2 id="confirm-dialog-title" className="mdt-text-lg mdt-font-semibold mdt-text-foreground">
            {title ?? t('confirm_dialog.title')}
          </h2>
          <p id="confirm-dialog-desc" className="mdt-mt-2 mdt-text-sm mdt-text-muted-foreground">
            {description ?? t('confirm_dialog.cannot_undo')}
          </p>
          <div className="mdt-mt-6 mdt-flex mdt-justify-end mdt-gap-3">
            <button
              type="button"
              onClick={onCancel}
              disabled={isLoading}
              className="mdt-rounded mdt-border mdt-border-border mdt-px-4 mdt-py-2 mdt-text-sm mdt-font-medium mdt-text-foreground hover:mdt-bg-accent"
            >
              {cancelLabel ?? t('actions.cancel')}
            </button>
            <button
              type="button"
              onClick={onConfirm}
              disabled={isLoading}
              className={cn(
                'mdt-rounded mdt-px-4 mdt-py-2 mdt-text-sm mdt-font-medium',
                destructive
                  ? 'mdt-bg-destructive mdt-text-destructive-foreground hover:mdt-bg-destructive/90'
                  : 'mdt-bg-primary mdt-text-primary-foreground hover:mdt-bg-primary/90',
              )}
            >
              {isLoading ? t('status.saving') : (confirmLabel ?? t('actions.confirm'))}
            </button>
          </div>
        </div>
      </div>
    );
  },
);

ConfirmDialog.displayName = 'ConfirmDialog';

export { ConfirmDialog, type ConfirmDialogProps };
