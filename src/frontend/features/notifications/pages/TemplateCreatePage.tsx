// [traces-to: EP-FND-06]
import React, { useState } from 'react';
import { useNavigate } from 'react-router-dom';
import { useTranslation } from 'react-i18next';
import { useQueryClient } from '@tanstack/react-query';
import { PageHeader } from '@/components/common/PageHeader';
import { TemplateForm } from '../components/TemplateForm';
import { useCreateTemplate, notificationKeys } from '../services/notification-hooks';
import type { TemplateFormValues } from '../types';

function TemplateCreatePage(): React.JSX.Element {
  const { t } = useTranslation('notifications');
  const navigate = useNavigate();
  const queryClient = useQueryClient();
  const [serverError, setServerError] = useState<string | null>(null);

  const createMutation = useCreateTemplate({
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: notificationKeys.templates() });
      navigate('/admin/notifications');
    },
    onError: (error) => {
      setServerError(error.message ?? t('errors.save_failed'));
    },
  });

  const handleSubmit = (values: TemplateFormValues) => {
    setServerError(null);
    createMutation.mutate(values);
  };

  return (
    <div className="mdt-p-6">
      <PageHeader title={t('templates.create_title')} description={t('templates.create_description')} />
      <TemplateForm
        onSubmit={handleSubmit}
        isPending={createMutation.isPending}
        serverError={serverError}
      />
    </div>
  );
}

TemplateCreatePage.displayName = 'TemplateCreatePage';
export default TemplateCreatePage;
