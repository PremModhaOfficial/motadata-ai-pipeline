// [traces-to: FE-INC-01.1, FE-INC-01.2, FE-INC-01.3]
import React, { useState, useMemo, useCallback } from 'react';
import { useNavigate } from 'react-router-dom';
import { useTranslation } from 'react-i18next';
import { useIncidents } from '../services/incidents-api';
import type { Incident, IncidentStatus } from '../types';
import { PageHeader } from '@/components/common/PageHeader';
import { StatusBadge } from '@/components/common/StatusBadge';
import { Skeleton } from '@/components/common/Skeleton';
import { EmptyState } from '@/components/common/EmptyState';
import { cn } from '@/utils/cn';
import { formatDate } from '@/utils/format';

const STATUS_VARIANT_MAP: Record<IncidentStatus, 'error' | 'warning' | 'pending' | 'active' | 'inactive'> = {
  open: 'error',
  in_progress: 'warning',
  pending: 'pending',
  resolved: 'active',
  closed: 'inactive',
};

const PRIORITY_VARIANT_MAP = {
  critical: 'error' as const,
  high: 'warning' as const,
  medium: 'info' as const,
  low: 'inactive' as const,
};

const STATUS_OPTIONS: Array<{ value: string; label: string }> = [
  { value: '', label: 'incidents:filters.all_statuses' },
  { value: 'open', label: 'incidents:status.open' },
  { value: 'in_progress', label: 'incidents:status.in_progress' },
  { value: 'pending', label: 'incidents:status.pending' },
  { value: 'resolved', label: 'incidents:status.resolved' },
  { value: 'closed', label: 'incidents:status.closed' },
];

function IncidentListPage(): React.JSX.Element {
  const { t } = useTranslation('incidents');
  const navigate = useNavigate();
  const [search, setSearch] = useState('');
  const [debouncedSearch, setDebouncedSearch] = useState('');
  const [statusFilter, setStatusFilter] = useState('');
  const debounceRef = React.useRef<ReturnType<typeof setTimeout>>();

  const filters = useMemo(() => {
    const f: Record<string, unknown> = {};
    if (debouncedSearch) f.search = debouncedSearch;
    if (statusFilter) f.status = statusFilter;
    return f;
  }, [debouncedSearch, statusFilter]);

  const { data, isLoading, isError, error } = useIncidents(filters);

  const handleSearchChange = useCallback((e: React.ChangeEvent<HTMLInputElement>) => {
    const val = e.target.value;
    setSearch(val);
    if (debounceRef.current) clearTimeout(debounceRef.current);
    debounceRef.current = setTimeout(() => setDebouncedSearch(val), 300);
  }, []);

  const handleRowClick = useCallback((id: string) => {
    navigate(`/incidents/${id}`);
  }, [navigate]);

  if (isError) {
    return (
      <div className="mdt-p-6">
        <PageHeader title={t('list.title')} />
        <p className="mdt-text-sm mdt-text-destructive" role="alert">
          {error?.message ?? t('errors.load_failed')}
        </p>
      </div>
    );
  }

  const items = data?.items ?? [];

  return (
    <div className="mdt-p-6">
      <PageHeader
        title={t('list.title')}
        description={t('list.description')}
        actions={
          <button
            type="button"
            onClick={() => navigate('/incidents/create')}
            className={cn(
              'mdt-rounded-md mdt-bg-primary mdt-px-4 mdt-py-2',
              'mdt-text-sm mdt-font-medium mdt-text-primary-foreground',
              'hover:mdt-bg-primary/90 focus-visible:mdt-outline-2',
            )}
          >
            {t('list.create_button')}
          </button>
        }
      />
      <div className="mdt-mb-4 mdt-flex mdt-gap-3">
        <input
          type="search"
          placeholder={t('list.search_placeholder')}
          value={search}
          onChange={handleSearchChange}
          className={cn(
            'mdt-rounded-md mdt-border mdt-border-input mdt-bg-background mdt-px-3 mdt-py-2',
            'mdt-text-sm mdt-text-foreground placeholder:mdt-text-muted-foreground',
            'focus:mdt-outline-none focus:mdt-ring-2 focus:mdt-ring-ring mdt-w-64',
          )}
        />
        <select
          value={statusFilter}
          onChange={(e) => setStatusFilter(e.target.value)}
          aria-label={t('filters.status_label')}
          className={cn(
            'mdt-rounded-md mdt-border mdt-border-input mdt-bg-background mdt-px-3 mdt-py-2',
            'mdt-text-sm mdt-text-foreground focus:mdt-outline-none focus:mdt-ring-2 focus:mdt-ring-ring',
          )}
        >
          {STATUS_OPTIONS.map((opt) => (
            <option key={opt.value} value={opt.value}>{t(opt.label)}</option>
          ))}
        </select>
      </div>
      {isLoading ? (
        <div className="mdt-space-y-3" aria-busy="true">
          {Array.from({ length: 5 }).map((_, i) => (
            <Skeleton key={i} className="mdt-h-12 mdt-w-full" />
          ))}
        </div>
      ) : items.length === 0 ? (
        <EmptyState
          title={t('list.empty_title')}
          description={t('list.empty_description')}
          action={
            <button type="button" onClick={() => navigate('/incidents/create')}
              className="mdt-rounded-md mdt-bg-primary mdt-px-4 mdt-py-2 mdt-text-sm mdt-font-medium mdt-text-primary-foreground hover:mdt-bg-primary/90"
            >
              {t('list.create_button')}
            </button>
          }
        />
      ) : (
        <div className="mdt-overflow-x-auto mdt-rounded-md mdt-border mdt-border-border">
          <table className="mdt-w-full mdt-text-sm">
            <thead>
              <tr className="mdt-border-b mdt-border-border mdt-bg-muted/50">
                <th className="mdt-px-4 mdt-py-3 mdt-text-left mdt-font-medium">{t('fields.title')}</th>
                <th className="mdt-px-4 mdt-py-3 mdt-text-left mdt-font-medium">{t('fields.status')}</th>
                <th className="mdt-px-4 mdt-py-3 mdt-text-left mdt-font-medium">{t('fields.priority')}</th>
                <th className="mdt-px-4 mdt-py-3 mdt-text-left mdt-font-medium">{t('fields.assignee')}</th>
                <th className="mdt-px-4 mdt-py-3 mdt-text-left mdt-font-medium">{t('fields.created_at')}</th>
              </tr>
            </thead>
            <tbody>
              {items.map((incident: Incident) => (
                <tr
                  key={incident.id}
                  onClick={() => handleRowClick(incident.id)}
                  onKeyDown={(e) => { if (e.key === 'Enter') handleRowClick(incident.id); }}
                  tabIndex={0}
                  role="link"
                  className="mdt-cursor-pointer mdt-border-b mdt-border-border last:mdt-border-0 hover:mdt-bg-muted/30"
                >
                  <td className="mdt-px-4 mdt-py-3 mdt-font-medium mdt-text-foreground">{incident.title}</td>
                  <td className="mdt-px-4 mdt-py-3">
                    <StatusBadge label={t(`status.${incident.status}`)} variant={STATUS_VARIANT_MAP[incident.status]} />
                  </td>
                  <td className="mdt-px-4 mdt-py-3">
                    <StatusBadge label={t(`priority.${incident.priority}`)} variant={PRIORITY_VARIANT_MAP[incident.priority]} />
                  </td>
                  <td className="mdt-px-4 mdt-py-3 mdt-text-muted-foreground">{incident.assignee_name ?? t('list.unassigned')}</td>
                  <td className="mdt-px-4 mdt-py-3 mdt-text-muted-foreground">{formatDate(incident.created_at, { format: 'relative' })}</td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      )}
    </div>
  );
}

IncidentListPage.displayName = 'IncidentListPage';
export default IncidentListPage;
