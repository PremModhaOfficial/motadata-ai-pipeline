// [traces-to: frontend-scaffold]

/** Common paginated API response shape */
export interface PaginatedResponse<T> {
  items: T[];
  total: number;
  page: number;
  limit: number;
}

/** API error shape returned by backend */
export interface ApiErrorResponse {
  success: false;
  error: string;
  code?: string;
}

/** Generic ID type — all entity IDs are UUIDs */
export type EntityId = string;

/** Timestamp string (ISO 8601) */
export type IsoTimestamp = string;

/** Tenant ID — 8 hex chars, matches t_{8hex} schema naming */
export type TenantId = string;
