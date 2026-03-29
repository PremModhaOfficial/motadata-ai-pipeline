// [traces-to: ALL frontend features]
// Fetch wrapper: MsgPack decode, auth headers, {success, data} envelope unwrap
// Base URL from env var VITE_API_URL — NEVER hardcoded
import { decode as msgpackDecode } from '@msgpack/msgpack';
import { type ApiResponse, ApiClientError } from '@/types/api';

// Access token stored in memory ONLY — never localStorage, never sessionStorage
let _accessToken: string | null = null;

export function setAccessToken(token: string | null): void {
  _accessToken = token;
}

export function getAccessToken(): string | null {
  return _accessToken;
}

function getBaseUrl(): string {
  const url = import.meta.env.VITE_API_URL;
  if (!url) {
    throw new Error('VITE_API_URL environment variable is not set');
  }
  return url.replace(/\/$/, '');
}

type HttpMethod = 'GET' | 'POST' | 'PUT' | 'PATCH' | 'DELETE';

interface RequestOptions {
  method?: HttpMethod;
  body?: unknown;
  headers?: Record<string, string>;
  signal?: AbortSignal;
}

async function request<T>(path: string, options: RequestOptions = {}): Promise<T> {
  const { method = 'GET', body, headers = {}, signal } = options;

  const requestHeaders: Record<string, string> = {
    'Accept': 'application/x-msgpack',
    ...headers,
  };

  if (_accessToken) {
    requestHeaders['Authorization'] = `Bearer ${_accessToken}`;
  }

  if (body !== undefined) {
    requestHeaders['Content-Type'] = 'application/json';
  }

  const response = await fetch(`${getBaseUrl()}${path}`, {
    method,
    headers: requestHeaders,
    body: body !== undefined ? JSON.stringify(body) : undefined,
    signal,
    credentials: 'include', // Include HttpOnly cookies for refresh token
  });

  // Handle 401 — redirect to sign-in
  if (response.status === 401) {
    _accessToken = null;
    window.location.href = '/sign-in';
    throw new ApiClientError({ code: 'UNAUTHORIZED', message: 'Session expired. Please sign in again.' });
  }

  // Handle 403 — access denied
  if (response.status === 403) {
    throw new ApiClientError({ code: 'FORBIDDEN', message: 'Access denied.' });
  }

  // Decode response — prefer MsgPack if server supports it, else JSON fallback
  let envelope: ApiResponse<T>;
  const contentType = response.headers.get('content-type') ?? '';

  if (contentType.includes('application/x-msgpack')) {
    const buffer = await response.arrayBuffer();
    envelope = msgpackDecode(new Uint8Array(buffer)) as ApiResponse<T>;
  } else {
    envelope = (await response.json()) as ApiResponse<T>;
  }

  // Unwrap {success, data} envelope
  if (!envelope.success) {
    throw new ApiClientError(envelope.error ?? { code: 'UNKNOWN_ERROR', message: 'An unexpected error occurred.' });
  }

  return envelope.data;
}

export const apiClient = {
  get: <T>(path: string, signal?: AbortSignal): Promise<T> =>
    request<T>(path, { method: 'GET', signal }),

  post: <T>(path: string, body: unknown, signal?: AbortSignal): Promise<T> =>
    request<T>(path, { method: 'POST', body, signal }),

  put: <T>(path: string, body: unknown, signal?: AbortSignal): Promise<T> =>
    request<T>(path, { method: 'PUT', body, signal }),

  patch: <T>(path: string, body: unknown, signal?: AbortSignal): Promise<T> =>
    request<T>(path, { method: 'PATCH', body, signal }),

  delete: <T>(path: string, signal?: AbortSignal): Promise<T> =>
    request<T>(path, { method: 'DELETE', signal }),

  // postForm sends FormData (e.g., file uploads) through the standard envelope/auth pipeline.
  postForm: async <T>(path: string, formData: FormData, signal?: AbortSignal): Promise<T> => {
    const requestHeaders: Record<string, string> = {
      'Accept': 'application/x-msgpack',
    };
    if (_accessToken) {
      requestHeaders['Authorization'] = `Bearer ${_accessToken}`;
    }
    // Do NOT set Content-Type — browser sets multipart/form-data boundary automatically
    const response = await fetch(`${getBaseUrl()}${path}`, {
      method: 'POST',
      headers: requestHeaders,
      body: formData,
      signal,
      credentials: 'include',
    });
    if (response.status === 401) {
      _accessToken = null;
      window.location.href = '/sign-in';
      throw new ApiClientError({ code: 'UNAUTHORIZED', message: 'Session expired. Please sign in again.' });
    }
    const contentType = response.headers.get('content-type') ?? '';
    let envelope: ApiResponse<T>;
    if (contentType.includes('application/x-msgpack')) {
      const buffer = await response.arrayBuffer();
      const { decode: msgpackDecodeForm } = await import('@msgpack/msgpack');
      envelope = msgpackDecodeForm(new Uint8Array(buffer)) as ApiResponse<T>;
    } else {
      envelope = (await response.json()) as ApiResponse<T>;
    }
    if (!envelope.success) {
      throw new ApiClientError(envelope.error ?? { code: 'UNKNOWN_ERROR', message: 'An unexpected error occurred.' });
    }
    return envelope.data;
  },
};
