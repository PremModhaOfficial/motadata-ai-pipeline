// [traces-to: FE-INC-01.5]
import React, { forwardRef } from 'react';
import { useTranslation } from 'react-i18next';
import { cn } from '@/utils/cn';

export interface LinkSearchDialogProps extends React.HTMLAttributes<HTMLDivElement> {
  open?: boolean;
  onOpenChange?: (open: boolean) => void;
  onSelectEntity?: (entityType: string, entityId: string) => void;
  excludeEntityId?: string;
}

const LinkSearchDialog = forwardRef<HTMLDivElement, LinkSearchDialogProps>(
  ({ className, open: _open, onOpenChange: _onOpenChange, onSelectEntity: _onSelectEntity, excludeEntityId: _excludeEntityId, ...props }, ref) => {
    const { t } = useTranslation('incidents');

    return (
      <div ref={ref} className={cn('mdt-hidden', className)} role="dialog" aria-modal="true" aria-label={t('link_search_label', 'Search entities to link')} {...props}>
        <p className="mdt-text-sm mdt-text-muted-foreground">{t('link_search_placeholder', 'Link search dialog')}</p>
      </div>
    );
  },
);

LinkSearchDialog.displayName = 'LinkSearchDialog';

export { LinkSearchDialog };
