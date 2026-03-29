// [traces-to: FE-FND-02.2]
import React, { forwardRef } from 'react';
import { useTranslation } from 'react-i18next';
import { cn } from '@/utils/cn';

export interface GroupAssignmentDialogProps extends React.HTMLAttributes<HTMLDivElement> {
  open?: boolean;
  onOpenChange?: (open: boolean) => void;
  userId?: string;
  onAssign?: (groupId: string) => void;
}

const GroupAssignmentDialog = forwardRef<HTMLDivElement, GroupAssignmentDialogProps>(
  ({ className, open: _open, onOpenChange: _onOpenChange, userId: _userId, onAssign: _onAssign, ...props }, ref) => {
    const { t } = useTranslation('users');

    // TODO: Wire with Dialog + group list when implementing US-FND-02.2.02
    return (
      <div
        ref={ref}
        className={cn('mdt-hidden', className)}
        role="dialog"
        aria-modal="true"
        aria-label={t('group_assignment_label', 'Assign group')}
        {...props}
      >
        <p className="mdt-text-sm mdt-text-muted-foreground">
          {t('group_assignment_placeholder', 'Group assignment dialog')}
        </p>
      </div>
    );
  },
);

GroupAssignmentDialog.displayName = 'GroupAssignmentDialog';

export { GroupAssignmentDialog };
