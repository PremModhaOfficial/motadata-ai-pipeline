// [traces-to: FE-FND-03.1]
import { z } from 'zod';

export interface Role {
  id: string;
  name: string;
  description?: string;
  permissions: Permission[];
  is_system: boolean;
  user_count: number;
  created_at: string;
  updated_at: string;
  tenant_id: string;
}

export interface Permission {
  id: string;
  resource: string;
  action: string;
  description?: string;
}

export interface PermissionGroup {
  resource: string;
  permissions: Permission[];
}

export interface RoleListResponse {
  items: Role[];
  total: number;
  page: number;
  page_size: number;
  has_more: boolean;
}

// --- Zod Schemas ---

export const roleFormSchema = z.object({
  name: z.string().min(1, 'roles:errors.name_required').max(100),
  description: z.string().max(500).optional(),
  permissions: z.array(z.string().uuid()).min(1, 'roles:errors.permissions_required'),
});

export type RoleFormValues = z.infer<typeof roleFormSchema>;
