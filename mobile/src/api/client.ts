export const DEFAULT_TIMEOUT_MS = 10_000;

export class ApiError extends Error {
  readonly status?: number;

  constructor(message: string, status?: number) {
    super(message);
    this.name = 'ApiError';
    this.status = status;
  }
}

function getBaseUrl(): string {
  const url = process.env.EXPO_PUBLIC_API_URL;
  if (!url) {
    throw new ApiError(
      'EXPO_PUBLIC_API_URL is not configured. Create .env from .env.example and restart Expo.',
    );
  }
  return url.replace(/\/+$/, '');
}

export async function apiGet<T>(
  path: string,
  options: { timeoutMs?: number } = {},
): Promise<T> {
  const url = `${getBaseUrl()}${path}`;
  const controller = new AbortController();
  const timer = setTimeout(() => controller.abort(), options.timeoutMs ?? DEFAULT_TIMEOUT_MS);

  let response: Response;
  try {
    response = await fetch(url, {
      method: 'GET',
      headers: { Accept: 'application/json' },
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
    throw new ApiError(`Request failed with status ${response.status}: ${path}`, response.status);
  }

  try {
    return (await response.json()) as T;
  } catch {
    throw new ApiError(`Invalid JSON response from: ${path}`, response.status);
  }
}
