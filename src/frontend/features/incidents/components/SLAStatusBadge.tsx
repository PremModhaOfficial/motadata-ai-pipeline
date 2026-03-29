// [traces-to: FE-INC-01.3, FE-INC-05.2]
import React, { forwardRef } from 'react';
import { useTranslation } from 'react-i18next';
import { cva, type VariantProps } from 'class-variance-authority';
import { cn } from '@/utils/cn';

const slaStatusBadgeVariants = cva(
  'mdt-inline-flex mdt-items-center mdt-rounded-full mdt-px-2.5 mdt-py-0.5 mdt-text-xs mdt-font-medium',
  {
    variants: {
      status: {
        on_track: 'mdt-bg-green-100 mdt-text-green-800 dark:mdt-bg-green-900 dark:mdt-text-green-200',
        at_risk: 'mdt-bg-yellow-100 mdt-text-yellow-800 dark:mdt-bg-yellow-900 dark:mdt-text-yellow-200',
        breached: 'mdt-bg-destructive/10 mdt-text-destructive',
      },
    },
    defaultVariants: {
      status: 'on_track',
    },
  },
);

export type SLAStatusBadgeVariants = VariantProps<typeof slaStatusBadgeVariants>;

export interface SLAStatusBadgeProps extends React.HTMLAttributes<HTMLSpanElement>, SLAStatusBadgeVariants {
  responseBreached?: boolean;
  resolutionBreached?: boolean;
  label?: string;
}

const SLAStatusBadge = forwardRef<HTMLSpanElement, SLAStatusBadgeProps>(
  ({ className, status, responseBreached: _responseBreached, resolutionBreached: _resolutionBreached, label: _label, ...props }, ref) => {
    const { t } = useTranslation('incidents');

    return (
      <span
        ref={ref}
        className={cn(slaStatusBadgeVariants({ status }), className)}
        role="status"
        aria-label={t('sla_status_label', 'SLA status')}
        {...props}
      >
        {t(`sla_status_${status ?? 'on_track'}`, status ?? 'on_track')}
      </span>
    );
  },
);

SLAStatusBadge.displayName = 'SLAStatusBadge';

export { SLAStatusBadge, slaStatusBadgeVariants };
