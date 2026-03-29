// [traces-to: FE-INC-01.1, FE-INC-01.2, FE-INC-01.3, FE-INC-01.4, FE-INC-01.5, FE-INC-04.1, FE-INC-04.2, FE-INC-04.3, FE-INC-04.4]
import { z } from 'zod';

// --- Core Incident Types ---

export type IncidentStatus = 'open' | 'in_progress' | 'pending' | 'resolved' | 'closed';
export type IncidentPriority = 'critical' | 'high' | 'medium' | 'low';
export type ConversationVisibility = 'public' | 'private';
export type TaskStatus = 'pending' | 'in_progress' | 'completed' | 'cancelled';

export interface Incident {
  id: string;
  title: string;
  description: string;
  status: IncidentStatus;
  priority: IncidentPriority;
  category_id?: string;
  category_path?: string;
  assignee_id?: string;
  assignee_name?: string;
  group_id?: string;
  group_name?: string;
  reporter_id: string;
  reporter_name: string;
  custom_fields: Record<string, unknown>;
  tags: string[];
  sla_status?: SLAStatusInfo;
  created_at: string;
  updated_at: string;
  resolved_at?: string;
  closed_at?: string;
  tenant_id: string;
}

export interface SLAStatusInfo {
  response_due_at?: string;
  resolution_due_at?: string;
  response_breached: boolean;
  resolution_breached: boolean;
}

export interface IncidentListResponse {
  items: Incident[];
  total: number;
  page: number;
  page_size: number;
  has_more: boolean;
}

export interface IncidentListFilters {
  status?: IncidentStatus[];
  priority?: IncidentPriority[];
  assignee_id?: string;
  group_id?: string;
  category_id?: string;
  search?: string;
  created_from?: string;
  created_to?: string;
}

// --- Conversation ---

export interface ConversationEntry {
  id: string;
  incident_id: string;
  author_id: string;
  author_name: string;
  body: string;
  visibility: ConversationVisibility;
  created_at: string;
  updated_at: string;
}

// --- Worklog ---

export interface WorklogEntry {
  id: string;
  incident_id: string;
  performer_id: string;
  performer_name: string;
  description: string;
  time_spent_minutes: number;
  created_at: string;
}

// --- Task ---

export interface IncidentTask {
  id: string;
  incident_id: string;
  title: string;
  description?: string;
  status: TaskStatus;
  assignee_id?: string;
  assignee_name?: string;
  due_date?: string;
  created_at: string;
  updated_at: string;
}

// --- Audit ---

export interface AuditEntry {
  id: string;
  entity_type: string;
  entity_id: string;
  action: string;
  actor_id: string;
  actor_name: string;
  changes: Record<string, { old: unknown; new: unknown }>;
  timestamp: string;
}

// --- Entity Link ---

export interface EntityLink {
  id: string;
  source_type: string;
  source_id: string;
  target_type: string;
  target_id: string;
  link_type: string;
  created_at: string;
}

// --- Filter Preset ---

export interface FilterPreset {
  id: string;
  name: string;
  filters: IncidentListFilters;
  is_default: boolean;
  created_at: string;
}

// --- Assignee / Group options ---

export interface AssigneeOption {
  id: string;
  name: string;
  email: string;
}

export interface GroupOption {
  id: string;
  name: string;
}

// --- Zod Schemas ---

export const incidentCreateSchema = z.object({
  title: z.string().min(1, 'incidents:errors.title_required').max(500),
  description: z.string().min(1, 'incidents:errors.description_required'),
  priority: z.enum(['critical', 'high', 'medium', 'low']),
  category_id: z.string().uuid().optional(),
  custom_fields: z.record(z.unknown()).optional(),
});

export type IncidentCreateFormValues = z.infer<typeof incidentCreateSchema>;

export const incidentEditSchema = z.object({
  title: z.string().min(1, 'incidents:errors.title_required').max(500),
  description: z.string().min(1, 'incidents:errors.description_required'),
  priority: z.enum(['critical', 'high', 'medium', 'low']),
  category_id: z.string().uuid().optional(),
  custom_fields: z.record(z.unknown()).optional(),
});

export type IncidentEditFormValues = z.infer<typeof incidentEditSchema>;

export const conversationEntrySchema = z.object({
  body: z.string().min(1, 'incidents:errors.body_required'),
  visibility: z.enum(['public', 'private']).default('public'),
});

export type ConversationEntryFormValues = z.infer<typeof conversationEntrySchema>;

export const worklogEntrySchema = z.object({
  description: z.string().min(1, 'incidents:errors.worklog_description_required'),
  time_spent_minutes: z.number().int().positive('incidents:errors.time_positive'),
  performer_id: z.string().uuid().optional(),
});

export type WorklogEntryFormValues = z.infer<typeof worklogEntrySchema>;

export const taskFormSchema = z.object({
  title: z.string().min(1, 'incidents:errors.task_title_required').max(300),
  description: z.string().max(2000).optional(),
  assignee_id: z.string().uuid().optional(),
  due_date: z.string().optional(),
});

export type TaskFormValues = z.infer<typeof taskFormSchema>;

export const filterPresetSchema = z.object({
  name: z.string().min(1, 'incidents:errors.preset_name_required').max(100),
  filters: z.object({
    status: z.array(z.enum(['open', 'in_progress', 'pending', 'resolved', 'closed'])).optional(),
    priority: z.array(z.enum(['critical', 'high', 'medium', 'low'])).optional(),
    assignee_id: z.string().uuid().optional(),
    group_id: z.string().uuid().optional(),
    category_id: z.string().uuid().optional(),
    search: z.string().optional(),
  }),
});

export type FilterPresetFormValues = z.infer<typeof filterPresetSchema>;
