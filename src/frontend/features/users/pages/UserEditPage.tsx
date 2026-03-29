// [traces-to: FE-FND-02.3]
import React, { useState, useEffect } from 'react';
import { useForm } from 'react-hook-form';
import { zodResolver } from '@hookform/resolvers/zod';
import { useParams, useNavigate } from 'react-router-dom';
import { useTranslation } from 'react-i18next';
import { cn } from '@/utils/cn';
import { PageHeader } from '@/components/common/PageHeader';
import { Skeleton } from '@/components/common/Skeleton';
import { useUser, useUpdateUser } from '../services/users-api';
import { userEditSchema, type UserEditFormValues } from '../types';

const inputClasses = [
  'mdt-w-full mdt-rounded-md mdt-border mdt-border-input mdt-bg-background mdt-px-3 mdt-py-2 mdt-text-sm mdt-text-foreground',
  'placeholder:mdt-text-muted-foreground focus:mdt-outline-none focus:mdt-ring-2 focus:mdt-ring-ring',
].join(' ');

function UserEditPage(): React.JSX.Element {
  const { t } = useTranslation('users');
  const { id = '' } = useParams<{ id: string }>();
  const navigate = useNavigate();
  const [serverError, setServerError] = useState<string | null>(null);

  const { data: user, isLoading, isError, error: loadError } = useUser(id);

  const {
    register,
    handleSubmit,
    reset,
    formState: { errors, isSubmitting },
  } = useForm<UserEditFormValues>({
    resolver: zodResolver(userEditSchema),
    defaultValues: { first_name: '', last_name: '', phone: '' },
  });

  useEffect(() => {
    if (user) {
      reset({
        first_name: user.first_name,
        last_name: user.last_name,
        phone: user.phone ?? '',
      });
    }
  }, [user, reset]);

  const updateMutation = useUpdateUser();

  const onSubmit = (values: UserEditFormValues) => {
    setServerError(null);
    updateMutation.mutate(
      { id, data: values },
      {
        onSuccess: () => navigate(`/users/${id}`),
        onError: (err) => {
          setServerError(err.message ?? t('errors.update_failed'));
        },
      },
    );
  };

  if (isLoading) {
    return (
      <div className="mdt-space-y-4 mdt-p-6">
        <Skeleton className="mdt-h-8 mdt-w-64" />
        <Skeleton className="mdt-h-64 mdt-w-full mdt-max-w-lg" />
      </div>
    );
  }

  if (isError || !user) {
    return (
      <div className="mdt-p-6">
        <div role="alert" className="mdt-rounded-md mdt-border mdt-border-destructive/50 mdt-bg-destructive/10 mdt-p-4 mdt-text-sm mdt-text-destructive">
          {loadError?.message ?? t('errors.load_failed')}
        </div>
      </div>
    );
  }

  return (
    <div className="mdt-p-6">
      <PageHeader
        title={t('edit.title')}
        description={t('edit.description', { name: `${user.first_name} ${user.last_name}` })}
      />

      {serverError && (
        <div role="alert" className="mdt-mb-4 mdt-rounded-md mdt-border mdt-border-destructive/50 mdt-bg-destructive/10 mdt-p-3 mdt-text-sm mdt-text-destructive">
          {serverError}
        </div>
      )}

      <form onSubmit={handleSubmit(onSubmit)} noValidate className="mdt-max-w-lg mdt-space-y-4">
        <div className="mdt-grid mdt-grid-cols-2 mdt-gap-4">
          <div className="mdt-space-y-2">
            <label htmlFor="first_name" className="mdt-text-sm mdt-font-medium mdt-text-foreground">
              {t('fields.first_name')}
            </label>
            <input id="first_name" type="text" className={cn(inputClasses, errors.first_name && 'mdt-border-destructive')} {...register('first_name')} />
            {errors.first_name && <p className="mdt-text-xs mdt-text-destructive">{t(errors.first_name.message ?? '')}</p>}
          </div>
          <div className="mdt-space-y-2">
            <label htmlFor="last_name" className="mdt-text-sm mdt-font-medium mdt-text-foreground">
              {t('fields.last_name')}
            </label>
            <input id="last_name" type="text" className={cn(inputClasses, errors.last_name && 'mdt-border-destructive')} {...register('last_name')} />
            {errors.last_name && <p className="mdt-text-xs mdt-text-destructive">{t(errors.last_name.message ?? '')}</p>}
          </div>
        </div>

        <div className="mdt-space-y-2">
          <label htmlFor="phone" className="mdt-text-sm mdt-font-medium mdt-text-foreground">
            {t('fields.phone')}
            <span className="mdt-ml-1 mdt-text-xs mdt-text-muted-foreground">{t('fields.optional')}</span>
          </label>
          <input id="phone" type="tel" className={cn(inputClasses, errors.phone && 'mdt-border-destructive')} {...register('phone')} />
          {errors.phone && <p className="mdt-text-xs mdt-text-destructive">{t(errors.phone.message ?? '')}</p>}
        </div>

        <div className="mdt-flex mdt-gap-3 mdt-pt-4">
          <button
            type="submit"
            disabled={isSubmitting || updateMutation.isPending}
            className={cn(
              'mdt-rounded-md mdt-bg-primary mdt-px-4 mdt-py-2 mdt-text-sm mdt-font-medium mdt-text-primary-foreground',
              'hover:mdt-bg-primary/90 disabled:mdt-pointer-events-none disabled:mdt-opacity-50',
            )}
          >
            {updateMutation.isPending ? t('status.saving') : t('edit.submit')}
          </button>
          <button
            type="button"
            onClick={() => navigate(`/users/${id}`)}
            className="mdt-rounded-md mdt-border mdt-border-border mdt-px-4 mdt-py-2 mdt-text-sm mdt-font-medium mdt-text-foreground hover:mdt-bg-accent"
          >
            {t('actions.cancel')}
          </button>
        </div>
      </form>
    </div>
  );
}

UserEditPage.displayName = 'UserEditPage';

export default UserEditPage;
