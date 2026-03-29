// [traces-to: FE-FND-07.1, FE-FND-07.2]
import { z } from 'zod';

export interface AccountSettings {
  id: string;
  account_name: string;
  tenant_id: string;
  branding: BrandingSettings;
  locale: LocaleSettings;
  updated_at: string;
}

export interface BrandingSettings {
  logo_url?: string;
  primary_color: string;
  account_name: string;
}

export interface LocaleSettings {
  timezone: string;
  date_format: string;
  time_format: string;
  language: string;
  number_format: string;
}

export interface TimezoneOption {
  value: string;
  label: string;
  offset: string;
}

export interface DateFormatOption {
  value: string;
  label: string;
  example: string;
}

// --- Zod Schemas ---

export const brandingFormSchema = z.object({
  account_name: z.string().min(1, 'account:errors.name_required').max(200),
  primary_color: z
    .string()
    .regex(/^#[0-9A-Fa-f]{6}$/, 'account:errors.invalid_color'),
});

export type BrandingFormValues = z.infer<typeof brandingFormSchema>;

export const localeFormSchema = z.object({
  timezone: z.string().min(1, 'account:errors.timezone_required'),
  date_format: z.string().min(1, 'account:errors.date_format_required'),
  language: z.enum(['en', 'hi'], { required_error: 'account:errors.language_required' }),
});

export type LocaleFormValues = z.infer<typeof localeFormSchema>;
