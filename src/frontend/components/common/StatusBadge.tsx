// [traces-to: ALL frontend features]
import React, { forwardRef } from 'react';
import { cva, type VariantProps } from 'class-variance-authority';
import { cn } from '@/utils/cn';

const statusBadgeVariants = cva(
  'mdt-inline-flex mdt-items-center mdt-gap-1.5 mdt-rounded-full mdt-px-2.5 mdt-py-0.5 mdt-text-xs mdt-font-medium',
  {
    variants: {
      variant: {
        active: 'mdt-bg-green-100 mdt-text-green-800 dark:mdt-bg-green-900 dark:mdt-text-green-100',
        inactive: 'mdt-bg-gray-100 mdt-text-gray-600 dark:mdt-bg-gray-800 dark:mdt-text-gray-400',
        pending: 'mdt-bg-yellow-100 mdt-text-yellow-800 dark:mdt-bg-yellow-900 dark:mdt-text-yellow-100',
        error: 'mdt-bg-red-100 mdt-text-red-800 dark:mdt-bg-red-900 dark:mdt-text-red-100',
        warning: 'mdt-bg-orange-100 mdt-text-orange-800 dark:mdt-bg-orange-900 dark:mdt-text-orange-100',
        info: 'mdt-bg-blue-100 mdt-text-blue-800 dark:mdt-bg-blue-900 dark:mdt-text-blue-100',
      },
    },
    defaultVariants: {
      variant: 'info',
    },
  },
);

interface StatusBadgeProps
  extends React.HTMLAttributes<HTMLSpanElement>,
    VariantProps<typeof statusBadgeVariants> {
  label: string;
  showDot?: boolean;
}

const StatusBadge = forwardRef<HTMLSpanElement, StatusBadgeProps>(
  ({ label, variant, showDot = true, className, ...props }, ref) => {
    return (
      <span
        ref={ref}
        className={cn(statusBadgeVariants({ variant }), className)}
        {...props}
      >
        {showDot && (
          <span
            aria-hidden="true"
            className="mdt-h-1.5 mdt-w-1.5 mdt-rounded-full mdt-bg-current"
          />
        )}
        {label}
      </span>
    );
  },
);

StatusBadge.displayName = 'StatusBadge';

export { StatusBadge, statusBadgeVariants, type StatusBadgeProps };
