// [traces-to: FE-FND-02.2]
import React, { forwardRef } from 'react';
import { useTranslation } from 'react-i18next';
import { cn } from '@/utils/cn';

export interface RoleAssignmentDialogProps extends React.HTMLAttributes<HTMLDivElement> {
  open?: boolean;
  onOpenChange?: (open: boolean) => void;
  userId?: string;
  onAssign?: (roleId: string) => void;
}

const RoleAssignmentDialog = forwardRef<HTMLDivElement, RoleAssignmentDialogProps>(
  ({ className, open: _open, onOpenChange: _onOpenChange, userId: _userId, onAssign: _onAssign, ...props }, ref) => {
    const { t } = useTranslation('users');

    // TODO: Wire with Dialog + role list when implementing US-FND-02.2.01
    return (
      <div
        ref={ref}
        className={cn('mdt-hidden', className)}
        role="dialog"
        aria-modal="true"
        aria-label={t('role_assignment_label', 'Assign role')}
        {...props}
      >
        <p className="mdt-text-sm mdt-text-muted-foreground">
          {t('role_assignment_placeholder', 'Role assignment dialog')}
        </p>
      </div>
    );
  },
);

RoleAssignmentDialog.displayName = 'RoleAssignmentDialog';

export { RoleAssignmentDialog };
