// [traces-to: FE-FND-01.1, FE-FND-01.2]
import React, { forwardRef } from 'react';
import { Outlet } from 'react-router-dom';
import { cn } from '@/utils/cn';

const AuthLayout = forwardRef<HTMLDivElement, React.HTMLAttributes<HTMLDivElement>>(
  ({ className, ...props }, ref) => {
    return (
      <div
        ref={ref}
        className={cn(
          'mdt-flex mdt-min-h-screen mdt-flex-col mdt-items-center mdt-justify-center',
          'mdt-bg-background mdt-px-4',
          className,
        )}
        {...props}
      >
        {/* Skip navigation for accessibility */}
        <a href="#main-content" className="mdt-skip-link">
          Skip to main content
        </a>

        <header className="mdt-mb-8 mdt-text-center" role="banner">
          <div
            className="mdt-text-2xl mdt-font-bold mdt-text-foreground"
            aria-label="Motadata"
          >
            Motadata
          </div>
        </header>

        <main
          id="main-content"
          className="mdt-w-full mdt-max-w-sm"
          role="main"
          tabIndex={-1}
        >
          <Outlet />
        </main>
      </div>
    );
  },
);

AuthLayout.displayName = 'AuthLayout';

export { AuthLayout };
