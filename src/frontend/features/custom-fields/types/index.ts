// [traces-to: FE-INC-03.1, FE-INC-03.2, FE-INC-03.3]
import { z } from 'zod';

export type CustomFieldType = 'text' | 'number' | 'dropdown' | 'checkbox' | 'date' | 'textarea' | 'email' | 'url';

export type FieldVisibility = 'visible' | 'hidden' | 'read_only';

export interface CustomField {
  id: string;
  name: string;
  type: CustomFieldType;
  label: string;
  required: boolean;
  options?: DropdownOption[];
  hint_text?: string;
  default_value?: string;
  min?: number;
  max?: number;
  visibility: FieldVisibility;
  mandatory_rules: MandatoryRule[];
  sort_order: number;
  created_at: string;
  updated_at: string;
  tenant_id: string;
}

export interface DropdownOption {
  value: string;
  label: string;
  sort_order: number;
}

export interface MandatoryRule {
  type: 'always' | 'on_status' | 'on_priority';
  value?: string;
}

export interface CustomFieldListResponse {
  items: CustomField[];
  total: number;
}

// --- Zod Schemas ---

export const dropdownOptionSchema = z.object({
  value: z.string().min(1),
  label: z.string().min(1),
  sort_order: z.number().int().min(0),
});

export const mandatoryRuleSchema = z.object({
  type: z.enum(['always', 'on_status', 'on_priority']),
  value: z.string().optional(),
});

export const customFieldFormSchema = z.object({
  name: z.string().min(1, 'custom_fields:errors.name_required').max(100),
  type: z.enum(['text', 'number', 'dropdown', 'checkbox', 'date', 'textarea', 'email', 'url']),
  label: z.string().min(1, 'custom_fields:errors.label_required').max(200),
  required: z.boolean().default(false),
  options: z.array(dropdownOptionSchema).optional(),
  hint_text: z.string().max(500).optional(),
  default_value: z.string().optional(),
  min: z.number().optional(),
  max: z.number().optional(),
  visibility: z.enum(['visible', 'hidden', 'read_only']).default('visible'),
  mandatory_rules: z.array(mandatoryRuleSchema).default([]),
});

export type CustomFieldFormValues = z.infer<typeof customFieldFormSchema>;

export const fieldBehaviorFormSchema = z.object({
  hint_text: z.string().max(500).optional(),
  default_value: z.string().optional(),
  min: z.number().optional(),
  max: z.number().optional(),
  visibility: z.enum(['visible', 'hidden', 'read_only']).default('visible'),
  always_mandatory: z.boolean().default(false),
  mandatory_on_status: z.array(z.string()).default([]),
  mandatory_on_priority: z.array(z.string()).default([]),
});

export type FieldBehaviorFormValues = z.infer<typeof fieldBehaviorFormSchema>;
