// [traces-to: FE-INC-02.1, FE-INC-02.2]
import { z } from 'zod';

export interface Category {
  id: string;
  name: string;
  parent_id?: string;
  path: string;
  depth: number;
  is_parent_only: boolean;
  children?: Category[];
  created_at: string;
  updated_at: string;
  tenant_id: string;
}

export interface CategoryTreeNode {
  id: string;
  name: string;
  path: string;
  depth: number;
  is_parent_only: boolean;
  children: CategoryTreeNode[];
  isExpanded?: boolean;
}

export interface CategoryListResponse {
  items: Category[];
  total: number;
}

// --- Zod Schemas ---

export const categoryNodeFormSchema = z.object({
  name: z.string().min(1, 'categories:errors.name_required').max(200),
  parent_id: z.string().uuid().nullable().optional(),
  is_parent_only: z.boolean().default(false),
});

export type CategoryNodeFormValues = z.infer<typeof categoryNodeFormSchema>;
