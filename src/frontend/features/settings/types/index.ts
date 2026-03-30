// [traces-to: EP-FND-07]
import { z } from 'zod';

export interface AccountSettings {
  id: string;
  account_name: string;
  timezone: string;
  date_format: string;
  language: string;
  number_format: string;
  currency: string;
  updated_at: string;
}

export interface BrandingSettings {
  logo_url?: string;
  primary_color: string;
  accent_color: string;
}

// --- Zod Schemas ---

export const accountInfoSchema = z.object({
  account_name: z.string().min(1, 'settings:errors.name_required').max(200),
  timezone: z.string().min(1, 'settings:errors.timezone_required'),
  date_format: z.string().min(1, 'settings:errors.date_format_required'),
});

export type AccountInfoFormValues = z.infer<typeof accountInfoSchema>;

export const brandingSchema = z.object({
  primary_color: z.string().regex(/^#[0-9A-Fa-f]{6}$/, 'settings:errors.invalid_color'),
  accent_color: z.string().regex(/^#[0-9A-Fa-f]{6}$/, 'settings:errors.invalid_color'),
});

export type BrandingFormValues = z.infer<typeof brandingSchema>;

export const localeSchema = z.object({
  language: z.enum(['en', 'hi'], { required_error: 'settings:errors.language_required' }),
  number_format: z.string().min(1, 'settings:errors.number_format_required'),
  currency: z.string().min(1, 'settings:errors.currency_required'),
});

export type LocaleFormValues = z.infer<typeof localeSchema>;
