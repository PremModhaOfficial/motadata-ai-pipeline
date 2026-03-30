// [traces-to: FE-INC-01.5]
import React, { forwardRef } from 'react';
import { useTranslation } from 'react-i18next';
import { cn } from '@/utils/cn';
import type { EntityLink } from '../types';

export interface EntityLinkPanelProps extends React.HTMLAttributes<HTMLDivElement> {
  links?: EntityLink[];
  incidentId?: string;
  isLoading?: boolean;
  onAddLink?: () => void;
  onRemoveLink?: (linkId: string) => void;
}

const EntityLinkPanel = forwardRef<HTMLDivElement, EntityLinkPanelProps>(
  ({ className, links: _links, incidentId: _incidentId, isLoading: _isLoading, onAddLink: _onAddLink, onRemoveLink: _onRemoveLink, ...props }, ref) => {
    const { t } = useTranslation('incidents');

    return (
      <div ref={ref} className={cn('mdt-space-y-3', className)} aria-label={t('entity_link_panel_label', 'Related entities')} {...props}>
        <p className="mdt-text-sm mdt-text-muted-foreground">{t('entity_link_placeholder', 'Entity link panel')}</p>
      </div>
    );
  },
);

EntityLinkPanel.displayName = 'EntityLinkPanel';

export { EntityLinkPanel };
