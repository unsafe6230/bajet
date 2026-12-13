import { claimPairing, isValidCode, normalizeCode, PairingError } from '../src/api/pairing';

function response(status: number, body: unknown) {
  return {
    ok: status >= 200 && status < 300,
    status,
    text: async () => JSON.stringify(body),
  };
}

describe('pairing code', () => {
  it('keeps only six digits', () => {
    expect(normalizeCode('12a34 56')).toBe('123456');
    expect(normalizeCode('1234567')).toBe('123456');
    expect(isValidCode('123456')).toBe(true);
    expect(isValidCode('12345')).toBe(false);
  });

  it('rejects a short code before calling the server', async () => {
    const fetchImpl = jest.fn();
    await expect(
      claimPairing('http://localhost:8080', '123', 'Pixel', {
        fetchImpl: fetchImpl as unknown as typeof fetch,
      }),
    ).rejects.toMatchObject({ code: 'invalid_code' });
    expect(fetchImpl).not.toHaveBeenCalled();
  });

  it('rejects an invalid server address before calling the server', async () => {
    const fetchImpl = jest.fn();
    await expect(
      claimPairing('localhost:8080', '123456', 'Pixel', {
        fetchImpl: fetchImpl as unknown as typeof fetch,
      }),
    ).rejects.toMatchObject({ code: 'server_url' });
    expect(fetchImpl).not.toHaveBeenCalled();
  });

  it.each([
    [401, 'invalid_pairing_code', 'Kode tidak dikenali. Cek lagi di Pengaturan → Perangkat.'],
    [410, 'pairing_expired', 'Kode sudah kedaluwarsa. Buat kode baru di web.'],
    [429, 'pairing_locked', 'Terlalu banyak percobaan. Tunggu sebentar lalu coba lagi.'],
  ])('maps %i to a readable message', async (status, code, message) => {
    const fetchImpl = jest.fn(async () => response(status, { error: { code, message: 'server' } }));
    await expect(
      claimPairing('http://localhost:8080', '123456', 'Pixel', {
        fetchImpl: fetchImpl as unknown as typeof fetch,
      }),
    ).rejects.toEqual(new PairingError(code === 'invalid_pairing_code' ? 'invalid_code' : code === 'pairing_expired' ? 'expired' : 'locked', message));
  });

  it('returns the token, user, and budget on success', async () => {
    const fetchImpl = jest.fn(async () =>
      response(200, {
        token: 'bjt_x',
        user: { public_id: 'usr_1', username: 'demo', display_name: 'Budi' },
        budget: { public_id: 'bud_1', name: 'Rumah Demo' },
        scopes: ['budget:read'],
      }),
    );
    const result = await claimPairing('http://localhost:8080/', '123456', 'Pixel 7', {
      fetchImpl: fetchImpl as unknown as typeof fetch,
    });
    expect(result.server).toBe('http://localhost:8080');
    expect(result.claimed.token).toBe('bjt_x');
    expect(result.deviceName).toBe('Pixel 7');
  });
});
