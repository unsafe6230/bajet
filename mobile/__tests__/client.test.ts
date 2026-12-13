import {
  ApiClient,
  ApiError,
  describeApiError,
  setUnauthorizedHandler,
  validateServerUrl,
} from '../src/api/client';

function response(status: number, body: unknown) {
  return {
    ok: status >= 200 && status < 300,
    status,
    text: async () => (typeof body === 'string' ? body : JSON.stringify(body)),
  };
}

describe('validateServerUrl', () => {
  it('accepts host and port with http or https and strips trailing slashes', () => {
    expect(validateServerUrl('http://localhost:8080/')).toBe('http://localhost:8080');
    expect(validateServerUrl('https://bajet.example.id')).toBe('https://bajet.example.id');
    expect(validateServerUrl(' http://10.0.2.2:8080 ')).toBe('http://10.0.2.2:8080');
  });

  it('rejects paths, missing schemes, and non-http protocols', () => {
    expect(() => validateServerUrl('localhost:8080')).toThrow();
    expect(() => validateServerUrl('ftp://example.id')).toThrow();
    expect(() => validateServerUrl('http://example.id/api')).toThrow();
    expect(() => validateServerUrl('http://example.id?x=1')).toThrow();
    expect(() => validateServerUrl('')).toThrow();
  });
});

describe('ApiClient', () => {
  it('sends the device token as a bearer header on every request', async () => {
    const calls: RequestInit[] = [];
    const fetchImpl = async (_url: string, init: RequestInit) => {
      calls.push(init);
      return response(200, { items: [] });
    };
    const client = new ApiClient('http://localhost:8080', 'bjt_test', {
      fetchImpl: fetchImpl as unknown as typeof fetch,
    });
    await client.get('/api/v1/budgets');
    const headers = calls[0]!.headers as Record<string, string>;
    expect(headers.Authorization).toBe('Bearer bjt_test');
    expect(headers.Accept).toBe('application/json');
  });

  it('does not send authorization when there is no token (pairing claim)', async () => {
    const calls: RequestInit[] = [];
    const fetchImpl = async (_url: string, init: RequestInit) => {
      calls.push(init);
      return response(200, {});
    };
    const client = new ApiClient('http://localhost:8080', undefined, {
      fetchImpl: fetchImpl as unknown as typeof fetch,
    });
    await client.post('/api/v1/device-pairings/claim', { code: '123456' });
    const headers = calls[0]!.headers as Record<string, string>;
    expect(headers.Authorization).toBeUndefined();
  });

  it('maps 401 to an unauthorized callback and a typed error', async () => {
    const onUnauthorized = jest.fn();
    const fetchImpl = jest.fn(async () =>
      response(401, { error: { code: 'unauthorized', message: 'Sesi tidak ditemukan.' } }),
    );
    const client = new ApiClient('http://localhost:8080', 'bjt_test', {
      fetchImpl: fetchImpl as unknown as typeof fetch,
      onUnauthorized,
    });
    await expect(client.get('/api/v1/me')).rejects.toMatchObject({ status: 401, code: 'unauthorized' });
    expect(onUnauthorized).toHaveBeenCalledTimes(1);
    expect(describeApiError(new ApiError(401, 'unauthorized', 'Sesi tidak ditemukan.'))).toBe(
      'Sesi perangkat berakhir. Hubungkan ulang.',
    );
  });

  it('maps 403 insufficient_scope and 429 to Indonesian guidance', () => {
    expect(describeApiError(new ApiError(403, 'insufficient_scope', 'x'))).toBe(
      'Perangkat ini hanya bisa melihat.',
    );
    expect(describeApiError(new ApiError(429, 'pairing_locked', 'x'))).toBe(
      'Terlalu banyak percobaan. Coba lagi nanti.',
    );
    expect(describeApiError(new ApiError(422, 'invalid_input', 'Nominal salah.'))).toBe('Nominal salah.');
  });

  it('uses the module-level unauthorized handler when the client has none', async () => {
    const handler = jest.fn();
    setUnauthorizedHandler(handler);
    const fetchImpl = jest.fn(async () => response(401, { error: { code: 'unauthorized', message: 'x' } }));
    const client = new ApiClient('http://localhost:8080', 'bjt_test', {
      fetchImpl: fetchImpl as unknown as typeof fetch,
    });
    await expect(client.get('/api/v1/me')).rejects.toBeInstanceOf(ApiError);
    expect(handler).toHaveBeenCalled();
    setUnauthorizedHandler(undefined);
  });
});
