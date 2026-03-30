// [traces-to: EP-FND-06]
import React, { useState, useCallback } from 'react';
import { useNavigate } from 'react-router-dom';
import { useTranslation } from 'react-i18next';
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query';
import { apiClient } from '@/services/api-client';
import { PageHeader } from '@/components/common/PageHeader';
import { Skeleton } from '@/components/common/Skeleton';
import { cn } from '@/utils/cn';
import { SMTPConfigForm } from '../components/SMTPConfigForm';
import { SMTPTestButton } from '../components/SMTPTestButton';
import { TemplateList } from '../components/TemplateList';
import { DeliveryLogTable } from '../components/DeliveryLogTable';

interface NotificationPreference {
  id: string;
  channel: 'email' | 'in_app';
  event_type: string;
  enabled: boolean;
}

interface NotificationPreferencesResponse {
  items: NotificationPreference[];
}

const notifKeys = {
  all: ['notification-preferences'] as const,
};

const EVENT_TYPES = [
  'incident_created',
  'incident_assigned',
  'incident_resolved',
  'incident_escalated',
  'sla_breach_warning',
  'sla_breached',
  'comment_added',
  'task_assigned',
] as const;

const CHANNELS = ['email', 'in_app'] as const;

type Tab = 'preferences' | 'smtp' | 'templates' | 'delivery';

function NotificationSettingsPage(): React.JSX.Element {
  const { t } = useTranslation('notifications');
  const navigate = useNavigate();
  const queryClient = useQueryClient();
  const [activeTab, setActiveTab] = useState<Tab>('preferences');
  const [pendingToggles, setPendingToggles] = useState<Set<string>>(new Set());

  const { data, isLoading, isError, error } = useQuery<NotificationPreferencesResponse>({
    queryKey: notifKeys.all,
    queryFn: () => apiClient.get<NotificationPreferencesResponse>('/v1/notification-preferences'),
    staleTime: 120_000,
    gcTime: 300_000,
  });

  const toggleMutation = useMutation({
    mutationFn: (pref: { event_type: string; channel: string; enabled: boolean }) =>
      apiClient.patch<void>('/v1/notification-preferences', pref),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: notifKeys.all });
    },
    onSettled: (_d, _e, variables) => {
      setPendingToggles((prev) => {
        const next = new Set(prev);
        next.delete(`${variables.event_type}_${variables.channel}`);
        return next;
      });
    },
  });

  const isEnabled = useCallback((eventType: string, channel: string): boolean => {
    const items = data?.items ?? [];
    const pref = items.find((p) => p.event_type === eventType && p.channel === channel);
    return pref?.enabled ?? false;
  }, [data]);

  const handleToggle = useCallback((eventType: string, channel: string) => {
    const key = `${eventType}_${channel}`;
    setPendingToggles((prev) => new Set(prev).add(key));
    const currentEnabled = isEnabled(eventType, channel);
    toggleMutation.mutate({ event_type: eventType, channel, enabled: !currentEnabled });
  }, [isEnabled, toggleMutation]);

  const tabs: { id: Tab; label: string }[] = [
    { id: 'preferences', label: t('tabs.preferences') },
    { id: 'smtp', label: t('tabs.smtp') },
    { id: 'templates', label: t('tabs.templates') },
    { id: 'delivery', label: t('tabs.delivery') },
  ];

  return (
    <div className="mdt-p-6">
      <PageHeader
        title={t('settings.title')}
        description={t('settings.description')}
        actions={
          activeTab === 'templates' ? (
            <button
              type="button"
              onClick={() => navigate('/notifications/templates/new')}
              className={cn(
                'mdt-rounded-md mdt-bg-primary mdt-px-4 mdt-py-2 mdt-text-sm mdt-font-medium mdt-text-primary-foreground',
                'hover:mdt-bg-primary/90',
              )}
            >
              {t('templates.create')}
            </button>
          ) : undefined
        }
      />

      {/* Tab bar */}
      <div className="mdt-mb-6 mdt-border-b mdt-border-border" role="tablist" aria-label={t('settings.title')}>
        <div className="mdt-flex mdt-gap-0">
          {tabs.map((tab) => (
            <button
              key={tab.id}
              role="tab"
              aria-selected={activeTab === tab.id}
              aria-controls={`panel-${tab.id}`}
              onClick={() => setActiveTab(tab.id)}
              className={cn(
                'mdt-px-4 mdt-py-2.5 mdt-text-sm mdt-font-medium mdt-transition-colors',
                activeTab === tab.id
                  ? 'mdt-border-b-2 mdt-border-primary mdt-text-foreground'
                  : 'mdt-text-muted-foreground hover:mdt-text-foreground',
              )}
            >
              {tab.label}
            </button>
          ))}
        </div>
      </div>

      {/* Tab panels */}
      {activeTab === 'preferences' && (
        <div id="panel-preferences" role="tabpanel">
          {isError ? (
            <p className="mdt-text-sm mdt-text-destructive" role="alert">
              {(error as Error)?.message ?? t('errors.load_failed')}
            </p>
          ) : isLoading ? (
            <div className="mdt-space-y-3" aria-busy="true">
              {Array.from({ length: 5 }).map((_, i) => (
                <Skeleton key={i} className="mdt-h-12 mdt-w-full mdt-max-w-2xl" />
              ))}
            </div>
          ) : (
            <div className="mdt-max-w-2xl mdt-overflow-x-auto mdt-rounded-md mdt-border mdt-border-border">
              <table className="mdt-w-full mdt-text-sm">
                <thead>
                  <tr className="mdt-border-b mdt-border-border mdt-bg-muted/50">
                    <th className="mdt-px-4 mdt-py-3 mdt-text-left mdt-font-medium">{t('settings.event')}</th>
                    {CHANNELS.map((ch) => (
                      <th key={ch} className="mdt-px-4 mdt-py-3 mdt-text-center mdt-font-medium">
                        {t(`channel.${ch}`)}
                      </th>
                    ))}
                  </tr>
                </thead>
                <tbody>
                  {EVENT_TYPES.map((evt) => (
                    <tr key={evt} className="mdt-border-b mdt-border-border last:mdt-border-0">
                      <td className="mdt-px-4 mdt-py-3 mdt-text-foreground">{t(`event.${evt}`)}</td>
                      {CHANNELS.map((ch) => {
                        const key = `${evt}_${ch}`;
                        const loading = pendingToggles.has(key);
                        const checked = isEnabled(evt, ch);
                        return (
                          <td key={ch} className="mdt-px-4 mdt-py-3 mdt-text-center">
                            <button
                              type="button"
                              role="switch"
                              aria-checked={checked}
                              aria-label={`${t(`event.${evt}`)} ${t(`channel.${ch}`)}`}
                              disabled={loading}
                              onClick={() => handleToggle(evt, ch)}
                              className={cn(
                                'mdt-relative mdt-inline-flex mdt-h-6 mdt-w-11 mdt-shrink-0 mdt-cursor-pointer mdt-rounded-full mdt-border-2 mdt-border-transparent mdt-transition-colors',
                                'focus-visible:mdt-outline-none focus-visible:mdt-ring-2 focus-visible:mdt-ring-ring',
                                'disabled:mdt-cursor-not-allowed disabled:mdt-opacity-50',
                                checked ? 'mdt-bg-primary' : 'mdt-bg-input',
                              )}
                            >
                              <span
                                aria-hidden="true"
                                className={cn(
                                  'mdt-pointer-events-none mdt-inline-block mdt-h-5 mdt-w-5 mdt-rounded-full mdt-bg-background mdt-shadow-lg mdt-ring-0 mdt-transition-transform',
                                  checked ? 'mdt-translate-x-5' : 'mdt-translate-x-0',
                                )}
                              />
                            </button>
                          </td>
                        );
                      })}
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>
          )}
        </div>
      )}

      {activeTab === 'smtp' && (
        <div id="panel-smtp" role="tabpanel" className="mdt-max-w-2xl mdt-space-y-6">
          <SMTPConfigForm />
          <SMTPTestButton />
        </div>
      )}

      {activeTab === 'templates' && (
        <div id="panel-templates" role="tabpanel">
          <TemplateList />
        </div>
      )}

      {activeTab === 'delivery' && (
        <div id="panel-delivery" role="tabpanel">
          <DeliveryLogTable />
        </div>
      )}
    </div>
  );
}

NotificationSettingsPage.displayName = 'NotificationSettingsPage';
export default NotificationSettingsPage;
