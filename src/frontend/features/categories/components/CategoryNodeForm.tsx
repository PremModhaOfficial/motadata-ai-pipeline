// [traces-to: FE-INC-02.1]
import React, { forwardRef } from 'react';
import { useTranslation } from 'react-i18next';
import { cn } from '@/utils/cn';
import type { Category } from '../types';

export interface CategoryNodeFormProps extends React.HTMLAttributes<HTMLFormElement> {
  category?: Category;
  parentId?: string;
  onSubmit?: (e: React.FormEvent<HTMLFormElement>) => void;
  isSubmitting?: boolean;
  mode?: 'create' | 'edit';
}

const CategoryNodeForm = forwardRef<HTMLFormElement, CategoryNodeFormProps>(
  ({ className, category: _category, parentId: _parentId, onSubmit, isSubmitting: _isSubmitting, mode: _mode, ...props }, ref) => {
    const { t } = useTranslation('categories');

    return (
      <form ref={ref} className={cn('mdt-space-y-4', className)} onSubmit={onSubmit} aria-label={t('category_form_label', 'Category form')} noValidate {...props}>
        <p className="mdt-text-sm mdt-text-muted-foreground">{t('form_placeholder', 'Category form')}</p>
      </form>
    );
  },
);

CategoryNodeForm.displayName = 'CategoryNodeForm';

export { CategoryNodeForm };
