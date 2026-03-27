// [traces-to: frontend-scaffold]

const API_BASE = import.meta.env['VITE_API_URL'] ?? '';

export interface ApiEnvelope<T> {
  success: boolean;
  data: T;
  error?: string;
  message?: string;
}

export class ApiError extends Error {
  constructor(
    public readonly status: number,
    message: string,
  ) {
    super(message);
    this.name = 'ApiError';
  }
}

/**
 * Unwraps the backend {success, data} response envelope.
 * Throws ApiError on non-2xx or success=false.
 */
async function handleResponse<T>(response: Response): Promise<T> {
  if (!response.ok) {
    const text = await response.text().catch(() => 'Unknown error');
    throw new ApiError(response.status, text);
  }
  const body = (await response.json()) as ApiEnvelope<T>;
  if (!body.success) {
    throw new ApiError(response.status, body.error ?? body.message ?? 'Request failed');
  }
  return body.data;
}

function getAuthHeaders(): Record<string, string> {
  // Auth token is stored in memory by the auth module (HttpOnly cookie handles refresh).
  // The token is injected here from a module-level reference set after login.
  const token = tokenStore.get();
  return token ? { Authorization: `Bearer ${token}` } : {};
}

/** In-memory token store — NEVER persist to localStorage/sessionStorage. */
const tokenStore = (() => {
  let _token: string | null = null;
  return {
    get: (): string | null => _token,
    set: (t: string): void => {
      _token = t;
    },
    clear: (): void => {
      _token = null;
    },
  };
})();

export { tokenStore };

async function request<T>(
  method: string,
  path: string,
  body?: unknown,
): Promise<T> {
  const url = `${API_BASE}${path}`;
  const headers: Record<string, string> = {
    'Content-Type': 'application/json',
    ...getAuthHeaders(),
  };

  const response = await fetch(url, {
    method,
    headers,
    credentials: 'include',
    body: body !== undefined ? JSON.stringify(body) : null,
  });

  return handleResponse<T>(response);
}

export const apiClient = {
  get: <T>(path: string): Promise<T> => request<T>('GET', path),
  post: <T>(path: string, body: unknown): Promise<T> => request<T>('POST', path, body),
  put: <T>(path: string, body: unknown): Promise<T> => request<T>('PUT', path, body),
  patch: <T>(path: string, body: unknown): Promise<T> => request<T>('PATCH', path, body),
  delete: <T>(path: string): Promise<T> => request<T>('DELETE', path),
};
