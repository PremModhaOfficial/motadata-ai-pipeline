// [traces-to: EP-FND-06]
import { forwardRef } from 'react';
import { useNavigate } from 'react-router-dom';
import { useTranslation } from 'react-i18next';
import { useQueryClient } from '@tanstack/react-query';
import { cn } from '@/utils/cn';
import { Skeleton } from '@/components/common/Skeleton';
import { useTemplates, useDeleteTemplate, notificationKeys } from '../services/notification-hooks';
import type { EmailTemplate } from '../types';

const TemplateList = forwardRef<HTMLDivElement>(function TemplateList(_props, ref) {
  const { t } = useTranslation('notifications');
  const navigate = useNavigate();
  const queryClient = useQueryClient();
  const { data, isLoading, isError, error } = useTemplates();
  const deleteMutation = useDeleteTemplate({
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: notificationKeys.templates() });
    },
  });

  const handleDelete = (id: string) => {
    deleteMutation.mutate(id);
  };

  if (isLoading) {
    return (
      <div className="mdt-space-y-3" aria-busy="true">
        {Array.from({ length: 3 }).map((_, i) => (
          <Skeleton key={i} className="mdt-h-16 mdt-w-full" />
        ))}
      </div>
    );
  }

  if (isError) {
    return (
      <p className="mdt-text-sm mdt-text-destructive" role="alert">
        {(error as Error)?.message ?? t('errors.load_failed')}
      </p>
    );
  }

  const templates = data?.items ?? [];

  if (templates.length === 0) {
    return (
      <div ref={ref} className="mdt-py-8 mdt-text-center mdt-text-sm mdt-text-muted-foreground">
        {t('templates.empty')}
      </div>
    );
  }

  return (
    <div ref={ref} className="mdt-overflow-x-auto mdt-rounded-md mdt-border mdt-border-border">
      <table className="mdt-w-full mdt-text-sm">
        <thead>
          <tr className="mdt-border-b mdt-border-border mdt-bg-muted/50">
            <th className="mdt-px-4 mdt-py-3 mdt-text-left mdt-font-medium">{t('templates.name')}</th>
            <th className="mdt-px-4 mdt-py-3 mdt-text-left mdt-font-medium">{t('templates.event_type')}</th>
            <th className="mdt-px-4 mdt-py-3 mdt-text-center mdt-font-medium">{t('templates.status')}</th>
            <th className="mdt-px-4 mdt-py-3 mdt-text-right mdt-font-medium">{t('templates.actions')}</th>
          </tr>
        </thead>
        <tbody>
          {templates.map((tmpl: EmailTemplate) => (
            <tr key={tmpl.id} className="mdt-border-b mdt-border-border last:mdt-border-0">
              <td className="mdt-px-4 mdt-py-3 mdt-font-medium mdt-text-foreground">{tmpl.name}</td>
              <td className="mdt-px-4 mdt-py-3 mdt-text-muted-foreground">{t(`events.${tmpl.event_type}`, { defaultValue: tmpl.event_type })}</td>
              <td className="mdt-px-4 mdt-py-3 mdt-text-center">
                <span
                  className={cn(
                    'mdt-inline-flex mdt-rounded-full mdt-px-2 mdt-py-0.5 mdt-text-xs mdt-font-medium',
                    tmpl.is_active
                      ? 'mdt-bg-green-100 mdt-text-green-700 dark:mdt-bg-green-950 dark:mdt-text-green-300'
                      : 'mdt-bg-gray-100 mdt-text-gray-600 dark:mdt-bg-gray-800 dark:mdt-text-gray-400',
                  )}
                >
                  {tmpl.is_active ? t('templates.active') : t('templates.inactive')}
                </span>
              </td>
              <td className="mdt-px-4 mdt-py-3 mdt-text-right">
                <div className="mdt-flex mdt-justify-end mdt-gap-2">
                  <button
                    type="button"
                    onClick={() => navigate(`/notifications/templates/${tmpl.id}/edit`)}
                    className="mdt-rounded-md mdt-border mdt-border-border mdt-px-2.5 mdt-py-1 mdt-text-xs mdt-font-medium mdt-text-foreground hover:mdt-bg-accent"
                  >
                    {t('actions.edit')}
                  </button>
                  <button
                    type="button"
                    onClick={() => handleDelete(tmpl.id)}
                    disabled={deleteMutation.isPending}
                    className="mdt-rounded-md mdt-border mdt-border-destructive/50 mdt-px-2.5 mdt-py-1 mdt-text-xs mdt-font-medium mdt-text-destructive hover:mdt-bg-destructive/10 disabled:mdt-opacity-50"
                  >
                    {t('actions.delete')}
                  </button>
                </div>
              </td>
            </tr>
          ))}
        </tbody>
      </table>
    </div>
  );
});

TemplateList.displayName = 'TemplateList';
export { TemplateList };
