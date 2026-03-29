// [traces-to: FE-INC-05.2]
import React, { forwardRef } from 'react';
import { useTranslation } from 'react-i18next';
import { cva, type VariantProps } from 'class-variance-authority';
import { cn } from '@/utils/cn';

const slaBreachBadgeVariants = cva(
  'mdt-inline-flex mdt-items-center mdt-rounded-full mdt-px-2 mdt-py-0.5 mdt-text-xs mdt-font-medium',
  {
    variants: {
      breached: {
        true: 'mdt-bg-destructive/10 mdt-text-destructive',
        false: 'mdt-bg-green-100 mdt-text-green-800 dark:mdt-bg-green-900 dark:mdt-text-green-200',
      },
    },
    defaultVariants: {
      breached: false,
    },
  },
);

export type SLABreachBadgeVariants = VariantProps<typeof slaBreachBadgeVariants>;

export interface SLABreachBadgeProps extends React.HTMLAttributes<HTMLSpanElement>, SLABreachBadgeVariants {
  type?: 'response' | 'resolution';
}

const SLABreachBadge = forwardRef<HTMLSpanElement, SLABreachBadgeProps>(
  ({ className, breached, type: _type, ...props }, ref) => {
    const { t } = useTranslation('sla');

    return (
      <span
        ref={ref}
        className={cn(slaBreachBadgeVariants({ breached }), className)}
        role="status"
        aria-label={t(breached ? 'breach_label' : 'no_breach_label', breached ? 'SLA breached' : 'SLA on track')}
        {...props}
      >
        {t(breached ? 'breached' : 'on_track', breached ? 'Breached' : 'On track')}
      </span>
    );
  },
);

SLABreachBadge.displayName = 'SLABreachBadge';

export { SLABreachBadge, slaBreachBadgeVariants };
