// [traces-to: EP-FND-06]
import React, { useState } from 'react';
import { useParams, useNavigate } from 'react-router-dom';
import { useTranslation } from 'react-i18next';
import { useQueryClient } from '@tanstack/react-query';
import { PageHeader } from '@/components/common/PageHeader';
import { Skeleton } from '@/components/common/Skeleton';
import { TemplateForm } from '../components/TemplateForm';
import { TemplatePreview } from '../components/TemplatePreview';
import { useTemplate, useUpdateTemplate, notificationKeys } from '../services/notification-hooks';
import type { TemplateFormValues } from '../types';

function TemplateEditPage(): React.JSX.Element {
  const { t } = useTranslation('notifications');
  const { id } = useParams<{ id: string }>();
  const navigate = useNavigate();
  const queryClient = useQueryClient();
  const [serverError, setServerError] = useState<string | null>(null);

  const { data: template, isLoading, isError, error } = useTemplate(id ?? '');

  const updateMutation = useUpdateTemplate({
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: notificationKeys.templates() });
      navigate('/admin/notifications');
    },
    onError: (err) => {
      setServerError(err.message ?? t('errors.save_failed'));
    },
  });

  const handleSubmit = (values: TemplateFormValues) => {
    if (!id) return;
    setServerError(null);
    updateMutation.mutate({ id, data: values });
  };

  if (isLoading) {
    return (
      <div className="mdt-p-6 mdt-space-y-4" aria-busy="true">
        <Skeleton className="mdt-h-8 mdt-w-64" />
        <Skeleton className="mdt-h-60 mdt-w-full mdt-max-w-2xl" />
      </div>
    );
  }

  if (isError) {
    return (
      <div className="mdt-p-6">
        <PageHeader title={t('templates.edit_title')} />
        <p className="mdt-text-sm mdt-text-destructive" role="alert">
          {(error as Error)?.message ?? t('errors.load_failed')}
        </p>
      </div>
    );
  }

  return (
    <div className="mdt-p-6">
      <PageHeader title={t('templates.edit_title')} description={t('templates.edit_description')} />
      <div className="mdt-grid mdt-grid-cols-1 mdt-gap-6 lg:mdt-grid-cols-2">
        <TemplateForm
          template={template}
          onSubmit={handleSubmit}
          isPending={updateMutation.isPending}
          serverError={serverError}
        />
        {template && (
          <TemplatePreview subject={template.subject} body={template.body} />
        )}
      </div>
    </div>
  );
}

TemplateEditPage.displayName = 'TemplateEditPage';
export default TemplateEditPage;
