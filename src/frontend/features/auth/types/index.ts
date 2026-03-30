// [traces-to: FE-FND-01.1, FE-FND-01.2]
// Auth feature types — re-exports global auth types + feature-specific additions
import { z } from 'zod';
import { emailSchema, passwordSchema } from '@/utils/validation';

// Re-export from global types
export type {
  AuthUser,
  AuthTokens,
  AuthState,
  SignInCredentials,
  PasswordResetRequest,
  PasswordResetConfirm,
} from '@/types/auth';

/** Sign-in API response payload */
export interface SignInResponse {
  access_token: string;
  expires_at: number;
  user: {
    id: string;
    email: string;
    first_name: string;
    last_name: string;
    tenant_id: string;
    roles: string[];
    permissions: string[];
  };
}

/** Sign-out response */
export interface SignOutResponse {
  message: string;
}

/** Password reset request response */
export interface PasswordResetResponse {
  message: string;
}

/** Password reset confirm response */
export interface PasswordResetConfirmResponse {
  message: string;
}

// --- Zod Schemas (not wired to forms yet — wired per-story) ---

export const signInSchema = z.object({
  email: emailSchema,
  password: z.string().min(1, 'auth:errors.password_required'),
});

export type SignInFormValues = z.infer<typeof signInSchema>;

export const passwordResetSchema = z.object({
  email: emailSchema,
});

export type PasswordResetFormValues = z.infer<typeof passwordResetSchema>;

export const resetConfirmSchema = z
  .object({
    password: passwordSchema,
    confirm_password: z.string().min(1, 'auth:errors.confirm_required'),
  })
  .refine((data) => data.password === data.confirm_password, {
    message: 'auth:errors.passwords_mismatch',
    path: ['confirm_password'],
  });

export type ResetConfirmFormValues = z.infer<typeof resetConfirmSchema>;
