// [traces-to: ALL frontend features]
import React, { forwardRef } from 'react';
import { cn } from '@/utils/cn';

interface SkeletonProps extends React.HTMLAttributes<HTMLDivElement> {
  /** Override shape: default is rounded rectangle */
  variant?: 'rectangle' | 'circle' | 'text';
}

const Skeleton = forwardRef<HTMLDivElement, SkeletonProps>(
  ({ className, variant = 'rectangle', ...props }, ref) => {
    return (
      <div
        ref={ref}
        aria-busy="true"
        aria-label="Loading..."
        className={cn(
          'mdt-animate-pulse mdt-bg-muted',
          variant === 'circle' && 'mdt-rounded-full',
          variant === 'text' && 'mdt-rounded mdt-h-4',
          variant === 'rectangle' && 'mdt-rounded-md',
          className,
        )}
        {...props}
      />
    );
  },
);

Skeleton.displayName = 'Skeleton';

export { Skeleton, type SkeletonProps };
