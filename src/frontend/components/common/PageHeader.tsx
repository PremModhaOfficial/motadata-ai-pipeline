// [traces-to: ALL frontend features]
import React, { forwardRef } from 'react';
import { cn } from '@/utils/cn';

interface PageHeaderProps extends React.HTMLAttributes<HTMLDivElement> {
  title: string;
  description?: string;
  actions?: React.ReactNode;
}

const PageHeader = forwardRef<HTMLDivElement, PageHeaderProps>(
  ({ title, description, actions, className, ...props }, ref) => {
    return (
      <div
        ref={ref}
        className={cn('mdt-flex mdt-items-start mdt-justify-between mdt-gap-4 mdt-pb-6', className)}
        {...props}
      >
        <div>
          <h1 className="mdt-text-2xl mdt-font-bold mdt-tracking-tight mdt-text-foreground">
            {title}
          </h1>
          {description && (
            <p className="mdt-mt-1 mdt-text-sm mdt-text-muted-foreground">{description}</p>
          )}
        </div>
        {actions && (
          <div className="mdt-flex mdt-shrink-0 mdt-items-center mdt-gap-2">{actions}</div>
        )}
      </div>
    );
  },
);

PageHeader.displayName = 'PageHeader';

export { PageHeader, type PageHeaderProps };
