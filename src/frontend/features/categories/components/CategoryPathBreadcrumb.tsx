// [traces-to: FE-INC-02.1]
import React, { forwardRef } from 'react';
import { useTranslation } from 'react-i18next';
import { cn } from '@/utils/cn';

export interface CategoryPathBreadcrumbProps extends React.HTMLAttributes<HTMLElement> {
  path?: string;
  onSegmentClick?: (segmentIndex: number) => void;
}

const CategoryPathBreadcrumb = forwardRef<HTMLElement, CategoryPathBreadcrumbProps>(
  ({ className, path: _path, onSegmentClick: _onSegmentClick, ...props }, ref) => {
    const { t } = useTranslation('categories');

    return (
      <nav ref={ref} className={cn('mdt-flex mdt-items-center mdt-text-sm', className)} aria-label={t('breadcrumb_label', 'Category path')} {...props}>
        <span className="mdt-text-muted-foreground">{t('breadcrumb_placeholder', 'Category path')}</span>
      </nav>
    );
  },
);

CategoryPathBreadcrumb.displayName = 'CategoryPathBreadcrumb';

export { CategoryPathBreadcrumb };
