export const DEFAULT_TIMEOUT_MS = 10_000;
export const DEFAULT_UPLOAD_TIMEOUT_MS = 60_000;

export class ApiError extends Error {
  readonly status?: number;
  readonly code?: string;

  constructor(message: string, status?: number, code?: string) {
    super(message);
    this.name = 'ApiError';
    this.status = status;
    this.code = code;
  }
}

export function getApiBaseUrl(): string {
  const url = process.env.EXPO_PUBLIC_API_URL;
  if (!url) {
    throw new ApiError(
      'EXPO_PUBLIC_API_URL is not configured. Create .env from .env.example and restart Expo.',
    );
  }
  return url.replace(/\/+$/, '');
}

async function readError(response: Response, path: string): Promise<ApiError> {
  try {
    const body = (await response.json()) as { error?: { code?: string; message?: string } };
    const message = body.error?.message;
    if (message) {
      return new ApiError(message, response.status, body.error?.code);
    }
  } catch {
    // fall through to the generic message
  }
  return new ApiError(`Request failed with status ${response.status}: ${path}`, response.status);
}

async function request<T>(
  method: 'GET' | 'POST' | 'PATCH' | 'DELETE',
  path: string,
  options: {
    body?: unknown;
    formData?: FormData;
    timeoutMs?: number;
    accept?: string;
  } = {},
): Promise<T> {
  const url = `${getApiBaseUrl()}${path}`;
  const controller = new AbortController();
  const timer = setTimeout(() => controller.abort(), options.timeoutMs ?? DEFAULT_TIMEOUT_MS);

  const headers: Record<string, string> = { Accept: options.accept ?? 'application/json' };
  let body: BodyInit | undefined;
  if (options.formData) {
    body = options.formData;
  } else if (options.body !== undefined) {
    headers['Content-Type'] = 'application/json';
    body = JSON.stringify(options.body);
  }

  let response: Response;
  try {
    response = await fetch(url, {
      method,
      headers,
      body,
      signal: controller.signal,
    });
  } catch (error) {
    if (error instanceof Error && error.name === 'AbortError') {
      throw new ApiError(`Request timed out: ${path}`);
    }
    throw new ApiError(`Network request failed: ${path}`);
  } finally {
    clearTimeout(timer);
  }

  if (!response.ok) {
    throw await readError(response, path);
  }

  if (response.status === 204) {
    return undefined as T;
  }

  try {
    return (await response.json()) as T;
  } catch {
    throw new ApiError(`Invalid JSON response from: ${path}`, response.status);
  }
}

export function apiGet<T>(path: string, options: { timeoutMs?: number } = {}): Promise<T> {
  return request<T>('GET', path, options);
}

export function apiPost<T>(
  path: string,
  body?: unknown,
  options: { timeoutMs?: number } = {},
): Promise<T> {
  return request<T>('POST', path, { ...options, body });
}

export function apiPatch<T>(
  path: string,
  body: unknown,
  options: { timeoutMs?: number } = {},
): Promise<T> {
  return request<T>('PATCH', path, { ...options, body });
}

export function apiDelete(path: string, options: { timeoutMs?: number } = {}): Promise<void> {
  return request<void>('DELETE', path, options);
}

export function apiPostFormData<T>(
  path: string,
  formData: FormData,
  options: { timeoutMs?: number } = {},
): Promise<T> {
  return request<T>('POST', path, { ...options, formData });
}
