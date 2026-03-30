// [traces-to: ALL frontend features]
import { useAppSelector } from '@/store/index';

/**
 * Extract tenant_id from the authenticated user.
 * Throws if called outside an authenticated context.
 */
export function useTenantId(): string {
  const tenantId = useAppSelector((s) => s.auth.user?.tenant_id);

  if (!tenantId) {
    throw new Error('useTenantId: No authenticated user. Ensure this hook is used inside an authenticated route.');
  }

  return tenantId;
}

/**
 * Safe version — returns undefined if not authenticated.
 */
export function useTenantIdSafe(): string | undefined {
  return useAppSelector((s) => s.auth.user?.tenant_id);
}
