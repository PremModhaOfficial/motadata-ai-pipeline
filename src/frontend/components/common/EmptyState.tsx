// [traces-to: ALL frontend features]
import React, { forwardRef } from 'react';
import { cn } from '@/utils/cn';

interface EmptyStateProps extends React.HTMLAttributes<HTMLDivElement> {
  title: string;
  description?: string;
  action?: React.ReactNode;
  icon?: React.ReactNode;
}

const EmptyState = forwardRef<HTMLDivElement, EmptyStateProps>(
  ({ title, description, action, icon, className, ...props }, ref) => {
    return (
      <div
        ref={ref}
        className={cn(
          'mdt-flex mdt-flex-col mdt-items-center mdt-justify-center',
          'mdt-gap-4 mdt-py-16 mdt-text-center',
          className,
        )}
        {...props}
      >
        {icon && (
          <div className="mdt-text-muted-foreground" aria-hidden="true">
            {icon}
          </div>
        )}
        <div className="mdt-space-y-2">
          <p className="mdt-text-lg mdt-font-semibold mdt-text-foreground">{title}</p>
          {description && (
            <p className="mdt-text-sm mdt-text-muted-foreground">{description}</p>
          )}
        </div>
        {action && <div>{action}</div>}
      </div>
    );
  },
);

EmptyState.displayName = 'EmptyState';

export { EmptyState, type EmptyStateProps };
