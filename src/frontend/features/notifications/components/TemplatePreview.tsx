// [traces-to: EP-FND-06]
import { forwardRef, useMemo } from 'react';
import { useTranslation } from 'react-i18next';

interface TemplatePreviewProps {
  subject: string;
  body: string;
  sampleData?: Record<string, string>;
}

const DEFAULT_SAMPLE_DATA: Record<string, string> = {
  '{{incident_id}}': 'INC-00042',
  '{{incident_title}}': 'Server Down - Production',
  '{{assignee_name}}': 'Jane Smith',
  '{{reporter_name}}': 'John Doe',
  '{{priority}}': 'Critical',
  '{{status}}': 'Open',
  '{{created_at}}': new Date().toLocaleDateString(),
  '{{tenant_name}}': 'Acme Corp',
};

function renderTemplate(text: string, data: Record<string, string>): string {
  let rendered = text;
  for (const [key, value] of Object.entries(data)) {
    rendered = rendered.replaceAll(key, value);
  }
  return rendered;
}

const TemplatePreview = forwardRef<HTMLDivElement, TemplatePreviewProps>(
  function TemplatePreview({ subject, body, sampleData }, ref) {
    const { t } = useTranslation('notifications');
    const mergeData = { ...DEFAULT_SAMPLE_DATA, ...sampleData };

    const renderedSubject = useMemo(() => renderTemplate(subject, mergeData), [subject, mergeData]);
    const renderedBody = useMemo(() => renderTemplate(body, mergeData), [body, mergeData]);

    return (
      <div ref={ref} className="mdt-rounded-md mdt-border mdt-border-border mdt-bg-muted/30 mdt-p-4">
        <h3 className="mdt-mb-3 mdt-text-sm mdt-font-semibold mdt-text-foreground">
          {t('templates.preview')}
        </h3>
        <div className="mdt-space-y-3">
          <div>
            <span className="mdt-text-xs mdt-font-medium mdt-text-muted-foreground">{t('templates.subject')}:</span>
            <p className="mdt-mt-0.5 mdt-text-sm mdt-font-medium mdt-text-foreground">{renderedSubject || t('templates.no_subject')}</p>
          </div>
          <div>
            <span className="mdt-text-xs mdt-font-medium mdt-text-muted-foreground">{t('templates.body')}:</span>
            <div className="mdt-mt-1 mdt-rounded mdt-border mdt-border-border mdt-bg-background mdt-p-3">
              <pre className="mdt-whitespace-pre-wrap mdt-text-sm mdt-text-foreground">{renderedBody || t('templates.no_body')}</pre>
            </div>
          </div>
        </div>
      </div>
    );
  },
);

TemplatePreview.displayName = 'TemplatePreview';
export { TemplatePreview };
