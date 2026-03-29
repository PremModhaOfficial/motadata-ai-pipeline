// [traces-to: FE-FND-01.1]
import React, { forwardRef } from 'react';
import { useTranslation } from 'react-i18next';
import { cn } from '@/utils/cn';

export interface BrandingHeaderProps extends React.HTMLAttributes<HTMLDivElement> {
  /** Optional logo URL from account branding */
  logoUrl?: string;
  /** Account name override */
  accountName?: string;
}

const BrandingHeader = forwardRef<HTMLDivElement, BrandingHeaderProps>(
  ({ className, logoUrl: _logoUrl, accountName: _accountName, ...props }, ref) => {
    const { t } = useTranslation('auth');

    // TODO: Fetch branding from account settings when implementing US-FND-07.1
    return (
      <div
        ref={ref}
        className={cn('mdt-mb-6 mdt-text-center', className)}
        {...props}
      >
        <div
          className="mdt-text-2xl mdt-font-bold mdt-text-foreground"
          aria-label={t('app_name', 'Motadata')}
        >
          {t('app_name', 'Motadata')}
        </div>
      </div>
    );
  },
);

BrandingHeader.displayName = 'BrandingHeader';

export { BrandingHeader };
