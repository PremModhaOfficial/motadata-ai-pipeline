// [traces-to: EP-FND-06]
import { forwardRef } from 'react';
import { useForm } from 'react-hook-form';
import { zodResolver } from '@hookform/resolvers/zod';
import { useTranslation } from 'react-i18next';
import { cn } from '@/utils/cn';
import { templateFormSchema, type TemplateFormValues, type EmailTemplate } from '../types';

const inputClasses = [
  'mdt-w-full mdt-rounded-md mdt-border mdt-border-input mdt-bg-background mdt-px-3 mdt-py-2 mdt-text-sm mdt-text-foreground',
  'placeholder:mdt-text-muted-foreground focus:mdt-outline-none focus:mdt-ring-2 focus:mdt-ring-ring',
].join(' ');

const EVENT_TYPES = [
  'incident_created',
  'incident_assigned',
  'incident_resolved',
  'incident_escalated',
  'sla_breach_warning',
  'sla_breached',
  'comment_added',
  'password_reset',
] as const;

interface TemplateFormProps {
  template?: EmailTemplate;
  onSubmit: (values: TemplateFormValues) => void;
  isPending: boolean;
  serverError?: string | null;
}

const TemplateForm = forwardRef<HTMLFormElement, TemplateFormProps>(
  function TemplateForm({ template, onSubmit, isPending, serverError }, ref) {
    const { t } = useTranslation('notifications');

    const {
      register,
      handleSubmit,
      formState: { errors },
    } = useForm<TemplateFormValues>({
      resolver: zodResolver(templateFormSchema),
      defaultValues: template
        ? {
            name: template.name,
            subject: template.subject,
            body: template.body,
            event_type: template.event_type,
            is_active: template.is_active,
          }
        : { name: '', subject: '', body: '', event_type: '', is_active: true },
    });

    return (
      <form ref={ref} onSubmit={handleSubmit(onSubmit)} noValidate className="mdt-max-w-2xl mdt-space-y-4">
        <div className="mdt-space-y-2">
          <label htmlFor="tmpl-name" className="mdt-text-sm mdt-font-medium mdt-text-foreground">
            {t('templates.name')}
          </label>
          <input
            id="tmpl-name"
            type="text"
            className={cn(inputClasses, errors.name && 'mdt-border-destructive')}
            {...register('name')}
          />
          {errors.name && <p className="mdt-text-xs mdt-text-destructive">{t(errors.name.message ?? '')}</p>}
        </div>

        <div className="mdt-space-y-2">
          <label htmlFor="tmpl-event" className="mdt-text-sm mdt-font-medium mdt-text-foreground">
            {t('templates.event_type')}
          </label>
          <select
            id="tmpl-event"
            className={cn(inputClasses, errors.event_type && 'mdt-border-destructive')}
            {...register('event_type')}
          >
            <option value="">{t('templates.select_event')}</option>
            {EVENT_TYPES.map((evt) => (
              <option key={evt} value={evt}>
                {t(`events.${evt}`, { defaultValue: evt })}
              </option>
            ))}
          </select>
          {errors.event_type && <p className="mdt-text-xs mdt-text-destructive">{t(errors.event_type.message ?? '')}</p>}
        </div>

        <div className="mdt-space-y-2">
          <label htmlFor="tmpl-subject" className="mdt-text-sm mdt-font-medium mdt-text-foreground">
            {t('templates.subject')}
          </label>
          <input
            id="tmpl-subject"
            type="text"
            placeholder={t('templates.subject_placeholder')}
            className={cn(inputClasses, errors.subject && 'mdt-border-destructive')}
            {...register('subject')}
          />
          {errors.subject && <p className="mdt-text-xs mdt-text-destructive">{t(errors.subject.message ?? '')}</p>}
        </div>

        <div className="mdt-space-y-2">
          <label htmlFor="tmpl-body" className="mdt-text-sm mdt-font-medium mdt-text-foreground">
            {t('templates.body')}
          </label>
          <textarea
            id="tmpl-body"
            rows={10}
            placeholder={t('templates.body_placeholder')}
            className={cn(inputClasses, 'mdt-resize-y', errors.body && 'mdt-border-destructive')}
            {...register('body')}
          />
          {errors.body && <p className="mdt-text-xs mdt-text-destructive">{t(errors.body.message ?? '')}</p>}
          <p className="mdt-text-xs mdt-text-muted-foreground">{t('templates.merge_hint')}</p>
        </div>

        <label className="mdt-flex mdt-items-center mdt-gap-2 mdt-text-sm mdt-text-foreground">
          <input type="checkbox" className="mdt-rounded mdt-border-input" {...register('is_active')} />
          {t('templates.is_active')}
        </label>

        {serverError && (
          <p className="mdt-text-sm mdt-text-destructive" role="alert">{serverError}</p>
        )}

        <button
          type="submit"
          disabled={isPending}
          className={cn(
            'mdt-rounded-md mdt-bg-primary mdt-px-4 mdt-py-2 mdt-text-sm mdt-font-medium mdt-text-primary-foreground',
            'hover:mdt-bg-primary/90 disabled:mdt-pointer-events-none disabled:mdt-opacity-50',
          )}
        >
          {isPending ? t('status.saving') : t('actions.save')}
        </button>
      </form>
    );
  },
);

TemplateForm.displayName = 'TemplateForm';
export { TemplateForm };
