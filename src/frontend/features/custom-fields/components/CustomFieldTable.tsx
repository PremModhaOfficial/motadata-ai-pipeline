// [traces-to: FE-INC-03.1]
import React, { forwardRef } from 'react';
import { useTranslation } from 'react-i18next';
import { cn } from '@/utils/cn';
import type { CustomField } from '../types';

export interface CustomFieldTableProps extends React.HTMLAttributes<HTMLDivElement> {
  fields?: CustomField[];
  isLoading?: boolean;
  onRowClick?: (fieldId: string) => void;
  onEdit?: (fieldId: string) => void;
  onDelete?: (fieldId: string) => void;
  onReorder?: (fieldId: string, direction: 'up' | 'down') => void;
}

const CustomFieldTable = forwardRef<HTMLDivElement, CustomFieldTableProps>(
  ({ className, fields: _fields, isLoading: _isLoading, onRowClick: _onRowClick, onEdit: _onEdit, onDelete: _onDelete, onReorder: _onReorder, ...props }, ref) => {
    const { t } = useTranslation('custom-fields');

    return (
      <div ref={ref} className={cn('mdt-w-full', className)} role="table" aria-label={t('field_table_label', 'Custom fields')} {...props}>
        <p className="mdt-text-sm mdt-text-muted-foreground">{t('table_placeholder', 'Custom field table')}</p>
      </div>
    );
  },
);

CustomFieldTable.displayName = 'CustomFieldTable';

export { CustomFieldTable };
