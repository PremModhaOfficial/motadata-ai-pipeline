// [traces-to: FE-FND-07.1]
import React, { forwardRef } from 'react';
import { useTranslation } from 'react-i18next';
import { cn } from '@/utils/cn';

export interface LogoUploaderProps extends React.HTMLAttributes<HTMLDivElement> {
  currentLogoUrl?: string;
  onUpload?: (file: File) => void;
  onRemove?: () => void;
  isUploading?: boolean;
  maxSizeBytes?: number;
  acceptedFormats?: string[];
}

const LogoUploader = forwardRef<HTMLDivElement, LogoUploaderProps>(
  ({
    className,
    currentLogoUrl: _currentLogoUrl,
    onUpload: _onUpload,
    onRemove: _onRemove,
    isUploading: _isUploading,
    ...props
  }, ref) => {
    const { t } = useTranslation('account');

    // TODO: Wire file input + preview when implementing US-FND-07.1.02
    return (
      <div
        ref={ref}
        className={cn(
          'mdt-flex mdt-items-center mdt-gap-4 mdt-rounded-lg mdt-border mdt-border-dashed mdt-border-border mdt-p-4',
          className,
        )}
        role="group"
        aria-label={t('logo_uploader_label', 'Logo upload')}
        {...props}
      >
        <div className="mdt-h-16 mdt-w-16 mdt-rounded-md mdt-bg-muted" />
        <p className="mdt-text-sm mdt-text-muted-foreground">
          {t('logo_upload_hint', 'Upload your organization logo (PNG, SVG, max 2MB)')}
        </p>
      </div>
    );
  },
);

LogoUploader.displayName = 'LogoUploader';

export { LogoUploader };
