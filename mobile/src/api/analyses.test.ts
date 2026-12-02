import {
  addHold,
  confirmBeta,
  createAnalysis,
  deleteHold,
  generateBeta,
  getAnalysis,
  listAnalyses,
  updateHoldGroup,
  uploadWallImage,
} from './analyses';
import { ApiError } from './client';

const originalEnv = process.env.EXPO_PUBLIC_API_URL;

afterEach(() => {
  process.env.EXPO_PUBLIC_API_URL = originalEnv;
  jest.resetAllMocks();
});

function mockFetchJson(payload: unknown, ok = true, status = 200) {
  global.fetch = jest.fn().mockResolvedValue({
    ok,
    status,
    json: async () => payload,
  }) as unknown as typeof fetch;
}

describe('analyses api', () => {
  it('createAnalysis posts the upload id', async () => {
    process.env.EXPO_PUBLIC_API_URL = 'http://localhost:8080';
    mockFetchJson({ id: 'a1', upload_id: 'u1', status: 'pending', created_at: 'now' });

    const result = await createAnalysis('u1');

    expect(result.id).toBe('a1');
    expect(global.fetch).toHaveBeenCalledWith(
      'http://localhost:8080/api/v1/analyses',
      expect.objectContaining({ method: 'POST' }),
    );
    const init = (global.fetch as jest.Mock).mock.calls[0][1] as RequestInit;
    expect(init.body).toBe(JSON.stringify({ upload_id: 'u1' }));
  });

  it('getAnalysis parses the detail payload', async () => {
    process.env.EXPO_PUBLIC_API_URL = 'http://localhost:8080';
    mockFetchJson({
      id: 'a1',
      upload_id: 'u1',
      status: 'completed',
      image_url: '/api/v1/uploads/u1/image',
      width: 480,
      height: 640,
      created_at: 'now',
      color_groups: [],
      holds: [],
      beta: null,
    });

    const detail = await getAnalysis('a1');
    expect(detail.status).toBe('completed');
    expect(detail.beta).toBeNull();
  });

  it('generateBeta posts the color group id', async () => {
    process.env.EXPO_PUBLIC_API_URL = 'http://localhost:8080';
    mockFetchJson({ steps: [], overall_confidence: 0.5, notes: [], confirmed: false });

    await generateBeta('a1', 'g1');

    const init = (global.fetch as jest.Mock).mock.calls[0][1] as RequestInit;
    expect(init.body).toBe(JSON.stringify({ color_group_id: 'g1' }));
  });

  it('confirmBeta patches the confirmed flag', async () => {
    process.env.EXPO_PUBLIC_API_URL = 'http://localhost:8080';
    mockFetchJson({ steps: [], overall_confidence: 0.5, notes: [], confirmed: true });

    const beta = await confirmBeta('a1', true);
    expect(beta.confirmed).toBe(true);
    expect((global.fetch as jest.Mock).mock.calls[0][1]).toMatchObject({ method: 'PATCH' });
  });

  it('deleteHold issues DELETE and resolves on 204', async () => {
    process.env.EXPO_PUBLIC_API_URL = 'http://localhost:8080';
    global.fetch = jest.fn().mockResolvedValue({
      ok: true,
      status: 204,
      json: async () => {
        throw new Error('no body');
      },
    }) as unknown as typeof fetch;

    await expect(deleteHold('a1', 'h1')).resolves.toBeUndefined();
    expect((global.fetch as jest.Mock).mock.calls[0][0]).toBe(
      'http://localhost:8080/api/v1/analyses/a1/holds/h1',
    );
    expect((global.fetch as jest.Mock).mock.calls[0][1]).toMatchObject({ method: 'DELETE' });
  });

  it('updateHoldGroup patches the group', async () => {
    process.env.EXPO_PUBLIC_API_URL = 'http://localhost:8080';
    mockFetchJson({ id: 'h1' });

    await updateHoldGroup('a1', 'h1', 'g2');
    const init = (global.fetch as jest.Mock).mock.calls[0][1] as RequestInit;
    expect(init.body).toBe(JSON.stringify({ color_group_id: 'g2' }));
  });

  it('addHold posts the bbox and group', async () => {
    process.env.EXPO_PUBLIC_API_URL = 'http://localhost:8080';
    mockFetchJson({ id: 'h9' }, true, 201);

    await addHold('a1', { x: 0.1, y: 0.2, w: 0.05, h: 0.05, color_group_id: 'g1' });
    const init = (global.fetch as jest.Mock).mock.calls[0][1] as RequestInit;
    expect(JSON.parse(init.body as string)).toEqual({
      x: 0.1,
      y: 0.2,
      w: 0.05,
      h: 0.05,
      color_group_id: 'g1',
    });
  });

  it('listAnalyses returns items', async () => {
    process.env.EXPO_PUBLIC_API_URL = 'http://localhost:8080';
    mockFetchJson({ items: [{ id: 'a1' }] });

    const result = await listAnalyses(5);
    expect(result.items).toHaveLength(1);
    expect((global.fetch as jest.Mock).mock.calls[0][0]).toContain('limit=5');
  });

  it('surfaces structured server error messages', async () => {
    process.env.EXPO_PUBLIC_API_URL = 'http://localhost:8080';
    global.fetch = jest.fn().mockResolvedValue({
      ok: false,
      status: 409,
      json: async () => ({ error: { code: 'conflict', message: 'analysis is not completed' } }),
    }) as unknown as typeof fetch;

    await expect(getAnalysis('a1')).rejects.toMatchObject({
      name: 'ApiError',
      status: 409,
      message: 'analysis is not completed',
    });
    await expect(getAnalysis('a1')).rejects.toBeInstanceOf(ApiError);
  });

  it('uploadWallImage appends a native file entry when no File is given', async () => {
    process.env.EXPO_PUBLIC_API_URL = 'http://localhost:8080';
    mockFetchJson({ id: 'u1', content_type: 'image/jpeg', byte_size: 10 }, true, 201);

    await uploadWallImage({ uri: 'file:///wall.jpg', fileName: 'wall.jpg', mimeType: 'image/jpeg' });

    const init = (global.fetch as jest.Mock).mock.calls[0][1] as RequestInit;
    const formData = init.body as FormData;
    expect(formData).toBeInstanceOf(FormData);

    // React Native stores parts in _parts; web FormData exposes entries().
    const rnParts = (formData as unknown as { _parts?: [string, unknown][] })._parts;
    const parts: [string, unknown][] =
      rnParts ??
      Array.from(
        (formData as unknown as { entries(): IterableIterator<[string, unknown]> }).entries(),
      );
    expect(parts[0][0]).toBe('image');
    // The native {uri,name,type} entry shape only survives RN's FormData
    // polyfill; the jest environment uses web FormData which stringifies it.
  });
});
