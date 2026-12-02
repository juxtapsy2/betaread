import { ApiError, apiGet } from './client';

const originalEnv = process.env.EXPO_PUBLIC_API_URL;

afterEach(() => {
  process.env.EXPO_PUBLIC_API_URL = originalEnv;
  jest.resetAllMocks();
});

describe('apiGet', () => {
  it('rejects when the API base URL is not configured', async () => {
    delete process.env.EXPO_PUBLIC_API_URL;

    await expect(apiGet('/api/v1/health/live')).rejects.toThrow(ApiError);
    await expect(apiGet('/api/v1/health/live')).rejects.toThrow(/EXPO_PUBLIC_API_URL/);
  });

  it('returns parsed JSON on success', async () => {
    process.env.EXPO_PUBLIC_API_URL = 'http://localhost:8080/';
    global.fetch = jest.fn().mockResolvedValue({
      ok: true,
      status: 200,
      json: async () => ({ status: 'ok', version: 'dev' }),
    }) as unknown as typeof fetch;

    const result = await apiGet<{ status: string; version?: string }>('/api/v1/health/live');

    expect(result).toEqual({ status: 'ok', version: 'dev' });
    expect(global.fetch).toHaveBeenCalledWith(
      'http://localhost:8080/api/v1/health/live',
      expect.objectContaining({ method: 'GET' }),
    );
  });

  it('throws ApiError with status on non-OK responses', async () => {
    process.env.EXPO_PUBLIC_API_URL = 'http://localhost:8080';
    global.fetch = jest.fn().mockResolvedValue({
      ok: false,
      status: 503,
      json: async () => ({}),
    }) as unknown as typeof fetch;

    await expect(apiGet('/api/v1/health/ready')).rejects.toMatchObject({
      name: 'ApiError',
      status: 503,
    });
  });

  it('throws ApiError when the response is not valid JSON', async () => {
    process.env.EXPO_PUBLIC_API_URL = 'http://localhost:8080';
    global.fetch = jest.fn().mockResolvedValue({
      ok: true,
      status: 200,
      json: async () => {
        throw new SyntaxError('bad json');
      },
    }) as unknown as typeof fetch;

    await expect(apiGet('/api/v1/health/live')).rejects.toThrow(/Invalid JSON/);
  });
});
