// [traces-to: FE-INC-01.1]
import React, { forwardRef } from 'react';
import { useTranslation } from 'react-i18next';
import { cn } from '@/utils/cn';
import type { Incident } from '../types';

export interface IncidentFormProps extends React.HTMLAttributes<HTMLFormElement> {
  incident?: Incident;
  onSubmit?: (e: React.FormEvent<HTMLFormElement>) => void;
  isSubmitting?: boolean;
  mode?: 'create' | 'edit';
}

const IncidentForm = forwardRef<HTMLFormElement, IncidentFormProps>(
  ({ className, incident: _incident, onSubmit, isSubmitting: _isSubmitting, mode = 'create', ...props }, ref) => {
    const { t } = useTranslation('incidents');

    return (
      <form
        ref={ref}
        className={cn('mdt-space-y-6', className)}
        onSubmit={onSubmit}
        aria-label={t(mode === 'create' ? 'create_form_label' : 'edit_form_label', mode === 'create' ? 'Create incident form' : 'Edit incident form')}
        noValidate
        {...props}
      >
        {/* TODO: Wire react-hook-form + incidentCreateSchema/incidentEditSchema */}
        <p className="mdt-text-sm mdt-text-muted-foreground">
          {t('form_placeholder', 'Incident form')}
        </p>
      </form>
    );
  },
);

IncidentForm.displayName = 'IncidentForm';

export { IncidentForm };
