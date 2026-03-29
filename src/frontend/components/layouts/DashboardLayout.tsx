// [traces-to: ALL dashboard features]
import React, { forwardRef } from 'react';
import { Outlet } from 'react-router-dom';
import { cn } from '@/utils/cn';
import { useAppSelector } from '@/store/index';

// Lazy-loaded sub-components to avoid circular deps at scaffold time
// Feature agents will replace these with real implementations
function SidebarPlaceholder(): React.JSX.Element {
  return (
    <nav
      aria-label="Main navigation"
      className="mdt-flex mdt-h-full mdt-w-full mdt-flex-col mdt-border-r mdt-border-border mdt-bg-background mdt-p-4"
    >
      <div className="mdt-text-sm mdt-font-semibold mdt-text-muted-foreground">Navigation</div>
    </nav>
  );
}

function TopNavPlaceholder(): React.JSX.Element {
  return (
    <header
      role="banner"
      className="mdt-flex mdt-h-14 mdt-items-center mdt-border-b mdt-border-border mdt-bg-background mdt-px-6"
    >
      <div className="mdt-ml-auto mdt-text-sm mdt-text-muted-foreground">User menu</div>
    </header>
  );
}

const DashboardLayout = forwardRef<HTMLDivElement, React.HTMLAttributes<HTMLDivElement>>(
  ({ className, ...props }, ref) => {
    const isCollapsed = useAppSelector((s) => s.sidebar.isCollapsed);

    return (
      <div
        ref={ref}
        className={cn('mdt-flex mdt-h-screen mdt-overflow-hidden mdt-bg-background', className)}
        {...props}
      >
        {/* Skip navigation for accessibility */}
        <a href="#main-content" className="mdt-skip-link">
          Skip to main content
        </a>

        {/* Sidebar */}
        <aside
          aria-label="Sidebar navigation"
          className={cn(
            'mdt-flex-shrink-0 mdt-transition-all mdt-duration-200',
            isCollapsed ? 'mdt-w-16' : 'mdt-w-64',
          )}
        >
          <SidebarPlaceholder />
        </aside>

        {/* Main area */}
        <div className="mdt-flex mdt-flex-1 mdt-flex-col mdt-overflow-hidden">
          <TopNavPlaceholder />
          <main
            id="main-content"
            role="main"
            tabIndex={-1}
            className="mdt-flex-1 mdt-overflow-y-auto mdt-p-6"
          >
            <Outlet />
          </main>
        </div>
      </div>
    );
  },
);

DashboardLayout.displayName = 'DashboardLayout';

export { DashboardLayout };
