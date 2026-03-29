// [traces-to: FE-FND-02.1]
import React, { useState } from 'react';
import { useForm } from 'react-hook-form';
import { zodResolver } from '@hookform/resolvers/zod';
import { useNavigate } from 'react-router-dom';
import { useTranslation } from 'react-i18next';
import { cn } from '@/utils/cn';
import { PageHeader } from '@/components/common/PageHeader';
import { useCreateUser } from '../services/users-api';
import { userCreateSchema, type UserCreateFormValues } from '../types';

const inputClasses = [
  'mdt-w-full mdt-rounded-md mdt-border mdt-border-input mdt-bg-background mdt-px-3 mdt-py-2 mdt-text-sm mdt-text-foreground',
  'placeholder:mdt-text-muted-foreground focus:mdt-outline-none focus:mdt-ring-2 focus:mdt-ring-ring',
].join(' ');

function UserCreatePage(): React.JSX.Element {
  const { t } = useTranslation('users');
  const navigate = useNavigate();
  const [serverError, setServerError] = useState<string | null>(null);

  const {
    register,
    handleSubmit,
    formState: { errors, isSubmitting },
  } = useForm<UserCreateFormValues>({
    resolver: zodResolver(userCreateSchema),
    defaultValues: { email: '', password: '', first_name: '', last_name: '', phone: '' },
  });

  const createMutation = useCreateUser();

  const onSubmit = (values: UserCreateFormValues) => {
    setServerError(null);
    createMutation.mutate(values, {
      onSuccess: () => navigate('/users'),
      onError: (error) => {
        setServerError(error.message ?? t('errors.create_failed'));
      },
    });
  };

  return (
    <div className="mdt-p-6">
      <PageHeader title={t('create.title')} description={t('create.description')} />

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
          <label htmlFor="email" className="mdt-text-sm mdt-font-medium mdt-text-foreground">
            {t('fields.email')}
          </label>
          <input id="email" type="email" autoComplete="email" className={cn(inputClasses, errors.email && 'mdt-border-destructive')} {...register('email')} />
          {errors.email && <p className="mdt-text-xs mdt-text-destructive">{t(errors.email.message ?? '')}</p>}
        </div>

        <div className="mdt-space-y-2">
          <label htmlFor="password" className="mdt-text-sm mdt-font-medium mdt-text-foreground">
            {t('fields.password')}
          </label>
          <input id="password" type="password" autoComplete="new-password" className={cn(inputClasses, errors.password && 'mdt-border-destructive')} {...register('password')} />
          {errors.password && <p className="mdt-text-xs mdt-text-destructive">{t(errors.password.message ?? '')}</p>}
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
            disabled={isSubmitting || createMutation.isPending}
            className={cn(
              'mdt-rounded-md mdt-bg-primary mdt-px-4 mdt-py-2 mdt-text-sm mdt-font-medium mdt-text-primary-foreground',
              'hover:mdt-bg-primary/90 disabled:mdt-pointer-events-none disabled:mdt-opacity-50',
            )}
          >
            {createMutation.isPending ? t('status.creating') : t('create.submit')}
          </button>
          <button
            type="button"
            onClick={() => navigate('/users')}
            className="mdt-rounded-md mdt-border mdt-border-border mdt-px-4 mdt-py-2 mdt-text-sm mdt-font-medium mdt-text-foreground hover:mdt-bg-accent"
          >
            {t('actions.cancel')}
          </button>
        </div>
      </form>
    </div>
  );
}

UserCreatePage.displayName = 'UserCreatePage';

export default UserCreatePage;
