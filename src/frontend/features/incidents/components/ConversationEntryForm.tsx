// [traces-to: FE-INC-04.1]
import React, { forwardRef } from 'react';
import { useTranslation } from 'react-i18next';
import { useForm } from 'react-hook-form';
import { zodResolver } from '@hookform/resolvers/zod';
import { conversationEntrySchema, type ConversationEntryFormValues } from '../types';
import { cn } from '@/utils/cn';

export interface ConversationEntryFormProps extends Omit<React.HTMLAttributes<HTMLFormElement>, 'onSubmit'> {
  incidentId?: string;
  onSubmitEntry: (values: ConversationEntryFormValues) => void;
  isSubmitting?: boolean;
}

const inputClass = cn(
  'mdt-w-full mdt-rounded-md mdt-border mdt-border-input mdt-bg-background mdt-px-3 mdt-py-2',
  'mdt-text-sm mdt-text-foreground placeholder:mdt-text-muted-foreground',
  'focus:mdt-outline-none focus:mdt-ring-2 focus:mdt-ring-ring',
);

const ConversationEntryForm = forwardRef<HTMLFormElement, ConversationEntryFormProps>(
  ({ className, onSubmitEntry, isSubmitting, ...props }, ref) => {
    const { t } = useTranslation('incidents');

    const {
      register,
      handleSubmit,
      reset,
      formState: { errors },
    } = useForm<ConversationEntryFormValues>({
      resolver: zodResolver(conversationEntrySchema),
      defaultValues: { body: '', visibility: 'public' },
    });

    const onSubmit = handleSubmit((values) => {
      onSubmitEntry(values);
      reset();
    });

    return (
      <form
        ref={ref}
        className={cn('mdt-space-y-3', className)}
        onSubmit={onSubmit}
        aria-label={t('collaboration.add_reply')}
        noValidate
        {...props}
      >
        <div>
          <textarea
            {...register('body')}
            rows={3}
            placeholder={t('collaboration.reply_placeholder')}
            className={cn(inputClass, 'mdt-resize-y', errors.body && 'mdt-border-destructive')}
            aria-invalid={Boolean(errors.body)}
            aria-describedby={errors.body ? 'conv-body-error' : undefined}
          />
          {errors.body && (
            <p id="conv-body-error" className="mdt-mt-1 mdt-text-xs mdt-text-destructive">
              {t(errors.body.message ?? 'errors.body_required')}
            </p>
          )}
        </div>
        <div className="mdt-flex mdt-items-center mdt-gap-3">
          <select
            {...register('visibility')}
            className={cn(inputClass, 'mdt-w-auto')}
            aria-label={t('collaboration.visibility_label')}
          >
            <option value="public">{t('collaboration.visibility_public')}</option>
            <option value="private">{t('collaboration.visibility_private')}</option>
          </select>
          <button
            type="submit"
            disabled={isSubmitting}
            className={cn(
              'mdt-rounded-md mdt-bg-primary mdt-px-4 mdt-py-2',
              'mdt-text-sm mdt-font-medium mdt-text-primary-foreground',
              'hover:mdt-bg-primary/90 disabled:mdt-opacity-50 disabled:mdt-cursor-not-allowed',
              'focus-visible:mdt-outline-2',
            )}
          >
            {isSubmitting ? t('collaboration.sending') : t('collaboration.send_reply')}
          </button>
        </div>
      </form>
    );
  },
);

ConversationEntryForm.displayName = 'ConversationEntryForm';

export { ConversationEntryForm };
