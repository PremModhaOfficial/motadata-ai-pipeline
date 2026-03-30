// [traces-to: ALL dashboard features]
import React, { forwardRef } from 'react';
import { Outlet, Link, useLocation } from 'react-router-dom';
import { cn } from '@/utils/cn';
import { useAppSelector } from '@/store/index';
import { setAccessToken } from '@/services/api-client';

interface NavItem {
  label: string;
  path: string;
  icon: string;
}

const navItems: NavItem[] = [
  { label: 'Dashboard', path: '/', icon: '📊' },
  { label: 'Incidents', path: '/incidents', icon: '🎫' },
  { label: 'Users', path: '/users', icon: '👥' },
  { label: 'Roles', path: '/roles', icon: '🔑' },
  { label: 'Categories', path: '/admin/categories', icon: '📁' },
  { label: 'Custom Fields', path: '/admin/custom-fields', icon: '📝' },
  { label: 'SLA', path: '/admin/sla', icon: '⏱️' },
  { label: 'Notifications', path: '/admin/notifications', icon: '📧' },
  { label: 'Settings', path: '/settings/account', icon: '⚙️' },
];

function Sidebar({ isCollapsed }: { isCollapsed: boolean }): React.JSX.Element {
  const location = useLocation();
  return (
    <nav
      aria-label="Main navigation"
      className="mdt-flex mdt-h-full mdt-w-full mdt-flex-col mdt-border-r mdt-border-border mdt-bg-background"
    >
      <div className="mdt-flex mdt-h-14 mdt-items-center mdt-border-b mdt-border-border mdt-px-4">
        <span className="mdt-text-lg mdt-font-bold mdt-text-foreground">
          {isCollapsed ? 'M' : 'Motadata'}
        </span>
      </div>
      <div className="mdt-flex mdt-flex-1 mdt-flex-col mdt-gap-1 mdt-p-2">
        {navItems.map((item) => {
          const isActive = location.pathname === item.path ||
            (item.path !== '/' && location.pathname.startsWith(item.path));
          return (
            <Link
              key={item.path}
              to={item.path}
              className={cn(
                'mdt-flex mdt-items-center mdt-gap-3 mdt-rounded-md mdt-px-3 mdt-py-2 mdt-text-sm mdt-transition-colors',
                isActive
                  ? 'mdt-bg-primary/10 mdt-text-primary mdt-font-medium'
                  : 'mdt-text-muted-foreground hover:mdt-bg-muted hover:mdt-text-foreground',
              )}
              aria-current={isActive ? 'page' : undefined}
            >
              <span>{item.icon}</span>
              {!isCollapsed && <span>{item.label}</span>}
            </Link>
          );
        })}
      </div>
    </nav>
  );
}

function TopNav(): React.JSX.Element {
  const authUser = useAppSelector((s) => s.auth.user);
  return (
    <header
      role="banner"
      className="mdt-flex mdt-h-14 mdt-items-center mdt-justify-between mdt-border-b mdt-border-border mdt-bg-background mdt-px-6"
    >
      <div className="mdt-text-sm mdt-text-muted-foreground">
        Motadata ITSM Platform
      </div>
      <div className="mdt-flex mdt-items-center mdt-gap-4">
        <span className="mdt-text-sm mdt-text-foreground">
          {authUser?.email || 'Dev User'}
        </span>
        <button
          onClick={() => { setAccessToken(null); window.location.href = '/sign-in'; }}
          className="mdt-text-sm mdt-text-muted-foreground hover:mdt-text-foreground"
        >
          Sign Out
        </button>
      </div>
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
          <Sidebar isCollapsed={isCollapsed} />
        </aside>

        {/* Main area */}
        <div className="mdt-flex mdt-flex-1 mdt-flex-col mdt-overflow-hidden">
          <TopNav />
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
