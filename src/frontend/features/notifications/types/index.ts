// [traces-to: EP-FND-06]
import { z } from 'zod';

export interface SMTPConfig {
  id: string;
  host: string;
  port: number;
  username: string;
  password: string;
  sender_email: string;
  sender_name: string;
  use_tls: boolean;
  enabled: boolean;
  updated_at: string;
}

export interface EmailTemplate {
  id: string;
  name: string;
  subject: string;
  body: string;
  event_type: string;
  merge_fields: string[];
  is_active: boolean;
  created_at: string;
  updated_at: string;
}

export interface DeliveryLogEntry {
  id: string;
  template_id: string;
  template_name: string;
  recipient: string;
  subject: string;
  status: 'sent' | 'failed' | 'pending' | 'bounced';
  error_message?: string;
  sent_at: string;
}

export interface DeliveryLogResponse {
  items: DeliveryLogEntry[];
  total: number;
  page: number;
  page_size: number;
  has_more: boolean;
}

export interface TemplateListResponse {
  items: EmailTemplate[];
  total: number;
}

export interface SMTPTestResult {
  success: boolean;
  message: string;
}

// --- Zod Schemas ---

export const smtpConfigSchema = z.object({
  host: z.string().min(1, 'notifications:errors.host_required'),
  port: z.coerce.number().int().min(1).max(65535, 'notifications:errors.invalid_port'),
  username: z.string().min(1, 'notifications:errors.username_required'),
  password: z.string().min(1, 'notifications:errors.password_required'),
  sender_email: z.string().email('notifications:errors.invalid_email'),
  sender_name: z.string().min(1, 'notifications:errors.sender_name_required'),
  use_tls: z.boolean(),
  enabled: z.boolean(),
});

export type SMTPConfigFormValues = z.infer<typeof smtpConfigSchema>;

export const templateFormSchema = z.object({
  name: z.string().min(1, 'notifications:errors.name_required').max(200),
  subject: z.string().min(1, 'notifications:errors.subject_required').max(500),
  body: z.string().min(1, 'notifications:errors.body_required'),
  event_type: z.string().min(1, 'notifications:errors.event_type_required'),
  is_active: z.boolean(),
});

export type TemplateFormValues = z.infer<typeof templateFormSchema>;
