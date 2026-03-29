// [traces-to: FE-INC-05.0, FE-INC-05.1, FE-INC-05.2, FE-INC-05.3]
import { z } from 'zod';

// --- Business Hours ---

export interface BusinessHours {
  id: string;
  name: string;
  timezone: string;
  working_days: WorkingDay[];
  holidays: Holiday[];
  is_default: boolean;
  created_at: string;
  updated_at: string;
  tenant_id: string;
}

export interface WorkingDay {
  day: number; // 0=Sunday, 6=Saturday
  enabled: boolean;
  start_time: string; // HH:MM
  end_time: string;   // HH:MM
}

export interface Holiday {
  date: string; // YYYY-MM-DD
  name: string;
  recurring: boolean;
}

// --- SLA Target ---

export type SLAMode = 'business_hours' | 'calendar_hours';

export interface SLATarget {
  id: string;
  priority: string;
  response_target_minutes: number;
  resolution_target_minutes: number;
  mode: SLAMode;
  business_hours_id?: string;
  created_at: string;
  updated_at: string;
  tenant_id: string;
}

// --- Escalation ---

export type SLAType = 'response' | 'resolution';

export interface EscalationRule {
  id: string;
  name: string;
  sla_type: SLAType;
  threshold_percent: number;
  levels: EscalationLevel[];
  is_active: boolean;
  created_at: string;
  updated_at: string;
  tenant_id: string;
}

export interface EscalationLevel {
  level: number;
  notify_user_ids: string[];
  notify_group_ids: string[];
  action: EscalationAction;
}

export type EscalationAction = 'notify' | 'reassign' | 'notify_and_reassign';

// --- SLA Timer (runtime) ---

export interface SLATimer {
  incident_id: string;
  response_due_at?: string;
  resolution_due_at?: string;
  response_met?: boolean;
  resolution_met?: boolean;
  response_elapsed_minutes?: number;
  resolution_elapsed_minutes?: number;
  is_paused: boolean;
}

// --- List Responses ---

export interface BusinessHoursListResponse {
  items: BusinessHours[];
  total: number;
}

export interface SLATargetListResponse {
  items: SLATarget[];
  total: number;
}

export interface EscalationRuleListResponse {
  items: EscalationRule[];
  total: number;
}

// --- Zod Schemas ---

const workingDaySchema = z.object({
  day: z.number().int().min(0).max(6),
  enabled: z.boolean(),
  start_time: z.string().regex(/^\d{2}:\d{2}$/, 'sla:errors.invalid_time'),
  end_time: z.string().regex(/^\d{2}:\d{2}$/, 'sla:errors.invalid_time'),
});

const holidaySchema = z.object({
  date: z.string().regex(/^\d{4}-\d{2}-\d{2}$/, 'sla:errors.invalid_date'),
  name: z.string().min(1, 'sla:errors.holiday_name_required').max(200),
  recurring: z.boolean().default(false),
});

export const businessHoursFormSchema = z.object({
  name: z.string().min(1, 'sla:errors.name_required').max(200),
  timezone: z.string().min(1, 'sla:errors.timezone_required'),
  working_days: z.array(workingDaySchema).length(7),
  holidays: z.array(holidaySchema).default([]),
});

export type BusinessHoursFormValues = z.infer<typeof businessHoursFormSchema>;

export const slaTargetFormSchema = z.object({
  priority: z.string().min(1, 'sla:errors.priority_required'),
  response_target_minutes: z.number().int().positive('sla:errors.positive_number'),
  resolution_target_minutes: z.number().int().positive('sla:errors.positive_number'),
  mode: z.enum(['business_hours', 'calendar_hours']),
  business_hours_id: z.string().uuid().optional(),
});

export type SLATargetFormValues = z.infer<typeof slaTargetFormSchema>;

const escalationLevelSchema = z.object({
  level: z.number().int().positive(),
  notify_user_ids: z.array(z.string().uuid()).default([]),
  notify_group_ids: z.array(z.string().uuid()).default([]),
  action: z.enum(['notify', 'reassign', 'notify_and_reassign']),
});

export const escalationRuleFormSchema = z.object({
  name: z.string().min(1, 'sla:errors.name_required').max(200),
  sla_type: z.enum(['response', 'resolution']),
  threshold_percent: z.number().int().min(1).max(100),
  levels: z.array(escalationLevelSchema).min(1, 'sla:errors.min_one_level'),
});

export type EscalationRuleFormValues = z.infer<typeof escalationRuleFormSchema>;
