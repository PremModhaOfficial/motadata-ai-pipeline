// [traces-to: ALL frontend features]
import React, { type ErrorInfo } from 'react';
import { cn } from '@/utils/cn';

interface ErrorBoundaryProps {
  children: React.ReactNode;
  fallback?: React.ReactNode;
}

interface ErrorBoundaryState {
  hasError: boolean;
  error: Error | null;
}

class ErrorBoundary extends React.Component<ErrorBoundaryProps, ErrorBoundaryState> {
  static displayName = 'ErrorBoundary';

  constructor(props: ErrorBoundaryProps) {
    super(props);
    this.state = { hasError: false, error: null };
  }

  static getDerivedStateFromError(error: Error): ErrorBoundaryState {
    return { hasError: true, error };
  }

  componentDidCatch(error: Error, info: ErrorInfo): void {
    console.error('[ErrorBoundary] Caught error:', error, info);
  }

  private handleRetry = (): void => {
    this.setState({ hasError: false, error: null });
  };

  render(): React.ReactNode {
    if (this.state.hasError) {
      if (this.props.fallback) return this.props.fallback;

      return (
        <div
          role="alert"
          className={cn(
            'mdt-flex mdt-flex-col mdt-items-center mdt-justify-center',
            'mdt-min-h-[200px] mdt-gap-4 mdt-p-8 mdt-text-center',
          )}
        >
          <p className="mdt-text-lg mdt-font-semibold mdt-text-destructive">
            Something went wrong
          </p>
          {this.state.error && (
            <p className="mdt-text-sm mdt-text-muted-foreground">
              {this.state.error.message}
            </p>
          )}
          <button
            type="button"
            onClick={this.handleRetry}
            className={cn(
              'mdt-rounded mdt-bg-primary mdt-px-4 mdt-py-2',
              'mdt-text-sm mdt-font-medium mdt-text-primary-foreground',
              'hover:mdt-bg-primary/90 focus-visible:mdt-outline focus-visible:mdt-outline-2',
            )}
          >
            Try again
          </button>
        </div>
      );
    }

    return this.props.children;
  }
}

export { ErrorBoundary };
