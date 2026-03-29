// [traces-to: ALL frontend features]
// API response envelope types — matches backend MsgPack wire format decoded to JS objects

/** Standard API response envelope from the backend */
export interface ApiResponse<T = unknown> {
  success: boolean;
  data: T;
  error?: ApiError;
  meta?: ResponseMeta;
}

export interface ApiError {
  code: string;
  message: string;
  details?: Record<string, string[]>;
}

export interface ResponseMeta {
  total?: number;
  page?: number;
  page_size?: number;
  has_more?: boolean;
}

/** Paginated list response */
export interface PaginatedResponse<T> {
  items: T[];
  total: number;
  page: number;
  page_size: number;
  has_more: boolean;
}

/** Standard pagination query params */
export interface PaginationParams {
  page?: number;
  page_size?: number;
  sort_by?: string;
  sort_order?: 'asc' | 'desc';
}

/** API client error thrown when response.success === false */
export class ApiClientError extends Error {
  public readonly code: string;
  public readonly details?: Record<string, string[]>;

  constructor(error: ApiError) {
    super(error.message);
    this.name = 'ApiClientError';
    this.code = error.code;
    this.details = error.details;
  }
}
