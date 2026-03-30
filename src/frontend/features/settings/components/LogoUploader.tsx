// [traces-to: EP-FND-07]
import React, { forwardRef, useRef, useCallback, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { cn } from '@/utils/cn';
import { useUploadLogo } from '../services/settings-hooks';

interface LogoUploaderProps {
  currentLogoUrl?: string;
}

const LogoUploader = forwardRef<HTMLDivElement, LogoUploaderProps>(
  function LogoUploader({ currentLogoUrl }, ref) {
    const { t } = useTranslation('settings');
    const fileRef = useRef<HTMLInputElement>(null);
    const [isDragOver, setIsDragOver] = useState(false);
    const uploadMutation = useUploadLogo();

    const handleFile = useCallback(
      (file: File) => {
        if (!file.type.startsWith('image/')) return;
        if (file.size > 2 * 1024 * 1024) return;
        uploadMutation.mutate(file);
      },
      [uploadMutation],
    );

    const handleDrop = useCallback(
      (e: React.DragEvent) => {
        e.preventDefault();
        setIsDragOver(false);
        const file = e.dataTransfer.files[0];
        if (file) handleFile(file);
      },
      [handleFile],
    );

    const handleDragOver = useCallback((e: React.DragEvent) => {
      e.preventDefault();
      setIsDragOver(true);
    }, []);

    const handleDragLeave = useCallback(() => {
      setIsDragOver(false);
    }, []);

    const handleChange = useCallback(
      (e: React.ChangeEvent<HTMLInputElement>) => {
        const file = e.target.files?.[0];
        if (file) handleFile(file);
      },
      [handleFile],
    );

    return (
      <div ref={ref} className="mdt-space-y-3">
        <div className="mdt-flex mdt-items-center mdt-gap-4">
          {currentLogoUrl ? (
            <img
              src={currentLogoUrl}
              alt={t('logo_alt')}
              className="mdt-h-16 mdt-w-16 mdt-rounded-md mdt-object-contain mdt-border mdt-border-border"
            />
          ) : (
            <div className="mdt-flex mdt-h-16 mdt-w-16 mdt-items-center mdt-justify-center mdt-rounded-md mdt-bg-muted mdt-text-xs mdt-text-muted-foreground">
              {t('no_logo')}
            </div>
          )}
        </div>

        <div
          role="button"
          tabIndex={0}
          aria-label={t('upload_logo')}
          onDrop={handleDrop}
          onDragOver={handleDragOver}
          onDragLeave={handleDragLeave}
          onClick={() => fileRef.current?.click()}
          onKeyDown={(e) => { if (e.key === 'Enter' || e.key === ' ') fileRef.current?.click(); }}
          className={cn(
            'mdt-flex mdt-cursor-pointer mdt-flex-col mdt-items-center mdt-justify-center mdt-rounded-md mdt-border-2 mdt-border-dashed mdt-p-6 mdt-text-center mdt-transition-colors',
            isDragOver
              ? 'mdt-border-primary mdt-bg-primary/5'
              : 'mdt-border-border hover:mdt-border-primary/50',
            uploadMutation.isPending && 'mdt-pointer-events-none mdt-opacity-50',
          )}
        >
          <input
            ref={fileRef}
            type="file"
            accept="image/*"
            onChange={handleChange}
            className="mdt-hidden"
            aria-label={t('upload_logo')}
          />
          <p className="mdt-text-sm mdt-text-muted-foreground">
            {uploadMutation.isPending ? t('status.uploading') : t('logo_drag_hint')}
          </p>
          <p className="mdt-mt-1 mdt-text-xs mdt-text-muted-foreground">{t('logo_requirements')}</p>
        </div>

        {uploadMutation.isError && (
          <p className="mdt-text-sm mdt-text-destructive" role="alert">
            {uploadMutation.error?.message ?? t('errors.save_failed')}
          </p>
        )}
        {uploadMutation.isSuccess && (
          <p className="mdt-text-sm mdt-text-green-600" role="status">{t('logo_uploaded')}</p>
        )}
      </div>
    );
  },
);

LogoUploader.displayName = 'LogoUploader';
export { LogoUploader };
