// [traces-to: FE-FND-02.1, FE-FND-02.2, FE-FND-02.3]
import { z } from 'zod';
import { emailSchema, passwordSchema } from '@/utils/validation';

/** User entity from the backend */
export interface User {
  id: string;
  email: string;
  first_name: string;
  last_name: string;
  phone?: string;
  status: UserStatus;
  location_id?: string;
  department_id?: string;
  roles: RoleSummary[];
  groups: GroupSummary[];
  created_at: string;
  updated_at: string;
  last_login_at?: string;
  tenant_id: string;
}

export type UserStatus = 'active' | 'inactive' | 'locked';

export interface RoleSummary {
  id: string;
  name: string;
}

export interface GroupSummary {
  id: string;
  name: string;
}

export interface UserListResponse {
  items: User[];
  total: number;
  page: number;
  page_size: number;
  has_more: boolean;
}

export interface UserListFilters {
  status?: UserStatus;
  role_id?: string;
  group_id?: string;
  search?: string;
}

// --- Zod Schemas ---

export const userCreateSchema = z.object({
  email: emailSchema,
  password: passwordSchema,
  first_name: z.string().min(1, 'users:errors.first_name_required').max(100),
  last_name: z.string().min(1, 'users:errors.last_name_required').max(100),
  phone: z.string().max(20).optional(),
  location_id: z.string().uuid().optional(),
  department_id: z.string().uuid().optional(),
});

export type UserCreateFormValues = z.infer<typeof userCreateSchema>;

export const userEditSchema = z.object({
  first_name: z.string().min(1, 'users:errors.first_name_required').max(100),
  last_name: z.string().min(1, 'users:errors.last_name_required').max(100),
  phone: z.string().max(20).optional(),
  location_id: z.string().uuid().optional(),
  department_id: z.string().uuid().optional(),
});

export type UserEditFormValues = z.infer<typeof userEditSchema>;
