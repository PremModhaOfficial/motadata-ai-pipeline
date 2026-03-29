// [traces-to: FE-INC-03.1, FE-INC-03.2]
import React from 'react';
import { useParams, useNavigate } from 'react-router-dom';
import { useTranslation } from 'react-i18next';
import { useForm, useFieldArray } from 'react-hook-form';
import { zodResolver } from '@hookform/resolvers/zod';
import { useQueryClient } from '@tanstack/react-query';
import { useCustomField, useUpdateCustomField, customFieldKeys } from '../services/custom-fields-api';
import { customFieldFormSchema, type CustomFieldFormValues, type CustomFieldType } from '../types';
import { PageHeader } from '@/components/common/PageHeader';
import { Skeleton } from '@/components/common/Skeleton';
import { cn } from '@/utils/cn';

const FIELD_TYPES: CustomFieldType[] = ['text', 'number', 'dropdown', 'checkbox', 'date', 'textarea', 'email', 'url'];
const VISIBILITY_OPTIONS = ['visible', 'hidden', 'read_only'] as const;

function CustomFieldEditPage(): React.JSX.Element {
  const { id = '' } = useParams<{ id: string }>();
  const { t } = useTranslation('custom_fields');
  const navigate = useNavigate();
  const queryClient = useQueryClient();
  const { data: field, isLoading, isError, error } = useCustomField(id);

  const updateField = useUpdateCustomField({
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: customFieldKeys.detail(id) });
      navigate('/admin/custom-fields');
    },
  });

  const { register, handleSubmit, control, watch, formState: { errors } } = useForm<CustomFieldFormValues>({
    resolver: zodResolver(customFieldFormSchema),
    values: field ? {
      name: field.name, type: field.type, label: field.label, required: field.required,
      visibility: field.visibility, options: field.options ?? [], mandatory_rules: field.mandatory_rules,
    } : undefined,
  });

  const { fields: optionFields, append, remove } = useFieldArray({ control, name: 'options' });
  const watchType = watch('type');

  const onSubmit = (data: CustomFieldFormValues) => {
    updateField.mutate({ id, data });
  };

  const inputClass = cn(
    'mdt-mt-1 mdt-w-full mdt-rounded-md mdt-border mdt-border-input mdt-bg-background mdt-px-3 mdt-py-2',
    'mdt-text-sm focus:mdt-outline-none focus:mdt-ring-2 focus:mdt-ring-ring',
  );

  if (isLoading) {
    return (
      <div className="mdt-p-6 mdt-space-y-4" aria-busy="true">
        <Skeleton className="mdt-h-8 mdt-w-64" />
        <Skeleton className="mdt-h-40 mdt-w-full mdt-max-w-2xl" />
      </div>
    );
  }

  if (isError || !field) {
    return (
      <div className="mdt-p-6">
        <PageHeader title={t('edit.title')} />
        <p className="mdt-text-sm mdt-text-destructive" role="alert">{error?.message ?? t('errors.load_failed')}</p>
      </div>
    );
  }

  return (
    <div className="mdt-p-6">
      <PageHeader title={t('edit.title')} description={t('edit.description', { name: field.name })} />
      <form onSubmit={handleSubmit(onSubmit)} className="mdt-max-w-2xl mdt-space-y-5">
        <div>
          <label htmlFor="cf-name" className="mdt-block mdt-text-sm mdt-font-medium mdt-text-foreground">{t('fields.name')}</label>
          <input id="cf-name" {...register('name')} className={cn(inputClass, errors.name && 'mdt-border-destructive')} />
          {errors.name && <p className="mdt-mt-1 mdt-text-xs mdt-text-destructive">{t(errors.name.message ?? '')}</p>}
        </div>
        <div>
          <label htmlFor="cf-label" className="mdt-block mdt-text-sm mdt-font-medium mdt-text-foreground">{t('fields.label')}</label>
          <input id="cf-label" {...register('label')} className={cn(inputClass, errors.label && 'mdt-border-destructive')} />
          {errors.label && <p className="mdt-mt-1 mdt-text-xs mdt-text-destructive">{t(errors.label.message ?? '')}</p>}
        </div>
        <div className="mdt-grid mdt-grid-cols-2 mdt-gap-4">
          <div>
            <label htmlFor="cf-type" className="mdt-block mdt-text-sm mdt-font-medium mdt-text-foreground">{t('fields.type')}</label>
            <select id="cf-type" {...register('type')} className={inputClass}>
              {FIELD_TYPES.map((ft) => <option key={ft} value={ft}>{t(`type.${ft}`)}</option>)}
            </select>
          </div>
          <div>
            <label htmlFor="cf-vis" className="mdt-block mdt-text-sm mdt-font-medium mdt-text-foreground">{t('fields.visibility')}</label>
            <select id="cf-vis" {...register('visibility')} className={inputClass}>
              {VISIBILITY_OPTIONS.map((v) => <option key={v} value={v}>{t(`visibility.${v}`)}</option>)}
            </select>
          </div>
        </div>
        <label className="mdt-flex mdt-items-center mdt-gap-2 mdt-text-sm mdt-cursor-pointer">
          <input type="checkbox" {...register('required')} className="mdt-rounded mdt-border-input" />
          <span className="mdt-text-foreground">{t('fields.required')}</span>
        </label>
        {watchType === 'dropdown' && (
          <fieldset className="mdt-space-y-3">
            <legend className="mdt-text-sm mdt-font-medium mdt-text-foreground mdt-mb-2">{t('fields.options')}</legend>
            {optionFields.map((optField, idx) => (
              <div key={optField.id} className="mdt-flex mdt-items-center mdt-gap-2">
                <input {...register(`options.${idx}.value`)} placeholder={t('fields.option_value')} className={cn(inputClass, 'mdt-mt-0')} />
                <input {...register(`options.${idx}.label`)} placeholder={t('fields.option_label')} className={cn(inputClass, 'mdt-mt-0')} />
                <input type="hidden" {...register(`options.${idx}.sort_order`, { valueAsNumber: true })} value={idx} />
                <button type="button" onClick={() => remove(idx)}
                  className="mdt-shrink-0 mdt-text-sm mdt-text-destructive hover:mdt-underline"
                  aria-label={t('actions.remove_option')}
                >&times;</button>
              </div>
            ))}
            <button type="button" onClick={() => append({ value: '', label: '', sort_order: optionFields.length })}
              className="mdt-text-sm mdt-text-primary hover:mdt-underline"
            >
              {t('actions.add_option')}
            </button>
          </fieldset>
        )}
        <div className="mdt-flex mdt-gap-3 mdt-pt-2">
          <button type="submit" disabled={updateField.isPending}
            className={cn(
              'mdt-rounded-md mdt-bg-primary mdt-px-4 mdt-py-2 mdt-text-sm mdt-font-medium mdt-text-primary-foreground',
              'hover:mdt-bg-primary/90 disabled:mdt-opacity-50',
            )}
          >
            {updateField.isPending ? t('status.saving') : t('actions.save')}
          </button>
          <button type="button" onClick={() => navigate('/admin/custom-fields')}
            className="mdt-rounded-md mdt-border mdt-border-border mdt-px-4 mdt-py-2 mdt-text-sm mdt-font-medium mdt-text-foreground hover:mdt-bg-accent"
          >
            {t('actions.cancel')}
          </button>
        </div>
        {updateField.isError && (
          <p className="mdt-text-sm mdt-text-destructive" role="alert">{updateField.error?.message ?? t('errors.update_failed')}</p>
        )}
      </form>
    </div>
  );
}

CustomFieldEditPage.displayName = 'CustomFieldEditPage';
export default CustomFieldEditPage;
