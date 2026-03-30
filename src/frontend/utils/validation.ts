// [traces-to: ALL frontend features]
// Common Zod schemas used across features
import { z } from 'zod';

export const emailSchema = z
  .string()
  .min(1, 'common.errors.required')
  .email('common.errors.invalid_email');

export const passwordSchema = z
  .string()
  .min(8, 'Password must be at least 8 characters')
  .regex(/[A-Z]/, 'Password must contain an uppercase letter')
  .regex(/[0-9]/, 'Password must contain a number');

export const uuidSchema = z.string().uuid();

export const paginationSchema = z.object({
  page: z.number().int().positive().default(1),
  page_size: z.number().int().min(1).max(100).default(25),
  sort_by: z.string().optional(),
  sort_order: z.enum(['asc', 'desc']).default('asc'),
});

export const idParamSchema = z.object({
  id: uuidSchema,
});
