// [traces-to: FE-INC-02.1, FE-INC-02.2]
import React, { useState, useCallback } from 'react';
import { useTranslation } from 'react-i18next';
import { useForm } from 'react-hook-form';
import { zodResolver } from '@hookform/resolvers/zod';
import { useQueryClient } from '@tanstack/react-query';
import {
  useCategoryTree, useCreateCategory, useUpdateCategory, useDeleteCategory, categoryKeys,
} from '../services/categories-api';
import { categoryNodeFormSchema, type CategoryNodeFormValues, type Category } from '../types';
import { PageHeader } from '@/components/common/PageHeader';
import { Skeleton } from '@/components/common/Skeleton';
import { EmptyState } from '@/components/common/EmptyState';
import { ConfirmDialog } from '@/components/common/ConfirmDialog';
import { cn } from '@/utils/cn';

function CategoryNode({ cat, depth, onEdit, onDelete }: {
  cat: Category; depth: number; onEdit: (c: Category) => void; onDelete: (c: Category) => void;
}) {
  const { t } = useTranslation('categories');
  const [expanded, setExpanded] = useState(true);
  const hasChildren = (cat.children?.length ?? 0) > 0;
  return (
    <div style={{ marginLeft: depth * 16 }}>
      <div className="mdt-flex mdt-items-center mdt-gap-2 mdt-py-1.5 mdt-group">
        {hasChildren ? (
          <button type="button" onClick={() => setExpanded((v) => !v)} className="mdt-text-xs mdt-text-muted-foreground mdt-w-4" aria-label={expanded ? t('actions.collapse') : t('actions.expand')}>
            {expanded ? '\u25BC' : '\u25B6'}
          </button>
        ) : <span className="mdt-w-4" />}
        <span className="mdt-text-sm mdt-text-foreground mdt-flex-1">{cat.name}</span>
        <div className="mdt-hidden group-hover:mdt-flex mdt-gap-2">
          <button type="button" onClick={() => onEdit(cat)} className="mdt-text-xs mdt-text-primary hover:mdt-underline">{t('actions.edit')}</button>
          <button type="button" onClick={() => onDelete(cat)} className="mdt-text-xs mdt-text-destructive hover:mdt-underline">{t('actions.delete')}</button>
        </div>
      </div>
      {expanded && cat.children?.map((child) => (
        <CategoryNode key={child.id} cat={child} depth={depth + 1} onEdit={onEdit} onDelete={onDelete} />
      ))}
    </div>
  );
}

function CategoryManagementPage(): React.JSX.Element {
  const { t } = useTranslation('categories');
  const queryClient = useQueryClient();
  const { data: tree, isLoading, isError, error } = useCategoryTree();
  const [editing, setEditing] = useState<Category | null>(null);
  const [showForm, setShowForm] = useState(false);
  const [deleteTarget, setDeleteTarget] = useState<Category | null>(null);

  const invalidate = useCallback(() => {
    queryClient.invalidateQueries({ queryKey: categoryKeys.tree() });
  }, [queryClient]);

  const createCat = useCreateCategory({ onSuccess: () => { invalidate(); resetForm(); } });
  const updateCat = useUpdateCategory({ onSuccess: () => { invalidate(); resetForm(); } });
  const deleteCat = useDeleteCategory({ onSuccess: () => { invalidate(); setDeleteTarget(null); } });

  const { register, handleSubmit, reset, formState: { errors } } = useForm<CategoryNodeFormValues>({
    resolver: zodResolver(categoryNodeFormSchema),
    defaultValues: { name: '', parent_id: null, is_parent_only: false },
  });

  const resetForm = () => { setShowForm(false); setEditing(null); reset({ name: '', parent_id: null, is_parent_only: false }); };
  const handleEdit = (cat: Category) => { setEditing(cat); setShowForm(true); reset({ name: cat.name, parent_id: cat.parent_id ?? null, is_parent_only: cat.is_parent_only }); };

  const onSubmit = (data: CategoryNodeFormValues) => {
    if (editing) { updateCat.mutate({ id: editing.id, data }); } else { createCat.mutate(data); }
  };

  const inputClass = cn(
    'mdt-mt-1 mdt-w-full mdt-rounded-md mdt-border mdt-border-input mdt-bg-background mdt-px-3 mdt-py-2',
    'mdt-text-sm focus:mdt-outline-none focus:mdt-ring-2 focus:mdt-ring-ring',
  );

  if (isError) {
    return (
      <div className="mdt-p-6">
        <PageHeader title={t('list.title')} />
        <p className="mdt-text-sm mdt-text-destructive" role="alert">{error?.message ?? t('errors.load_failed')}</p>
      </div>
    );
  }

  const categories = tree ?? [];

  return (
    <div className="mdt-p-6">
      <PageHeader title={t('list.title')} description={t('list.description')} actions={
        <button type="button" onClick={() => { resetForm(); setShowForm(true); }}
          className={cn('mdt-rounded-md mdt-bg-primary mdt-px-4 mdt-py-2 mdt-text-sm mdt-font-medium mdt-text-primary-foreground hover:mdt-bg-primary/90')}
        >{t('list.create_button')}</button>
      } />
      {showForm && (
        <form onSubmit={handleSubmit(onSubmit)} className="mdt-mb-6 mdt-max-w-md mdt-space-y-3 mdt-rounded-md mdt-border mdt-border-border mdt-p-4">
          <h3 className="mdt-text-sm mdt-font-semibold mdt-text-foreground">{editing ? t('form.edit_title') : t('form.create_title')}</h3>
          <div>
            <label htmlFor="cat-name" className="mdt-block mdt-text-sm mdt-font-medium mdt-text-foreground">{t('fields.name')}</label>
            <input id="cat-name" {...register('name')} className={cn(inputClass, errors.name && 'mdt-border-destructive')} />
            {errors.name && <p className="mdt-mt-1 mdt-text-xs mdt-text-destructive">{t(errors.name.message ?? '')}</p>}
          </div>
          <label className="mdt-flex mdt-items-center mdt-gap-2 mdt-text-sm mdt-cursor-pointer">
            <input type="checkbox" {...register('is_parent_only')} className="mdt-rounded mdt-border-input" />
            <span className="mdt-text-foreground">{t('fields.is_parent_only')}</span>
          </label>
          <div className="mdt-flex mdt-gap-2">
            <button type="submit" disabled={createCat.isPending || updateCat.isPending}
              className="mdt-rounded-md mdt-bg-primary mdt-px-3 mdt-py-1.5 mdt-text-sm mdt-font-medium mdt-text-primary-foreground hover:mdt-bg-primary/90 disabled:mdt-opacity-50"
            >{editing ? t('actions.save') : t('actions.create')}</button>
            <button type="button" onClick={resetForm}
              className="mdt-rounded-md mdt-border mdt-border-border mdt-px-3 mdt-py-1.5 mdt-text-sm mdt-font-medium mdt-text-foreground hover:mdt-bg-accent"
            >{t('actions.cancel')}</button>
          </div>
        </form>
      )}
      {isLoading ? (
        <div className="mdt-space-y-2" aria-busy="true">
          {Array.from({ length: 6 }).map((_, i) => <Skeleton key={i} className="mdt-h-8 mdt-w-full mdt-max-w-md" />)}
        </div>
      ) : categories.length === 0 ? (
        <EmptyState title={t('list.empty_title')} description={t('list.empty_description')} />
      ) : (
        <div className="mdt-max-w-lg mdt-rounded-md mdt-border mdt-border-border mdt-p-4">
          {categories.map((cat) => (
            <CategoryNode key={cat.id} cat={cat} depth={0} onEdit={handleEdit} onDelete={setDeleteTarget} />
          ))}
        </div>
      )}
      <ConfirmDialog
        open={deleteTarget !== null}
        title={t('delete_dialog.title')}
        description={t('delete_dialog.description', { name: deleteTarget?.name })}
        onConfirm={() => { if (deleteTarget) deleteCat.mutate(deleteTarget.id); }}
        onCancel={() => setDeleteTarget(null)}
        isLoading={deleteCat.isPending}
        destructive
      />
    </div>
  );
}

CategoryManagementPage.displayName = 'CategoryManagementPage';
export default CategoryManagementPage;
