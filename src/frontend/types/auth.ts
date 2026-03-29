// [traces-to: FE-FND-01.1, FE-FND-01.2]

export interface AuthUser {
  id: string;
  email: string;
  first_name: string;
  last_name: string;
  tenant_id: string;
  roles: string[];
  permissions: string[];
}

export interface AuthTokens {
  /** Access token — kept in memory only, NEVER persisted to localStorage */
  access_token: string;
  /** Refresh token — stored in HttpOnly cookie by the server */
  expires_at: number;
}

// AuthTokens are stored in module-level memory in api-client.ts ONLY.
// They MUST NOT appear in Redux state (serializable, inspectable via DevTools).
export interface AuthState {
  user: AuthUser | null;
  isAuthenticated: boolean;
  isLoading: boolean;
}

export interface SignInCredentials {
  email: string;
  password: string;
}

export interface PasswordResetRequest {
  email: string;
}

export interface PasswordResetConfirm {
  token: string;
  new_password: string;
  confirm_password: string;
}
