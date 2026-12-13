import { ApiClient, ApiError, validateServerUrl } from './client';
import type { ClaimResponse } from './types';

export class PairingError extends Error {
  code: string;

  constructor(code: string, message: string) {
    super(message);
    this.name = 'PairingError';
    this.code = code;
  }
}

export function normalizeCode(input: string): string {
  return input.replace(/\D/g, '').slice(0, 6);
}

export function isValidCode(code: string): boolean {
  return /^\d{6}$/.test(code);
}

function pairingMessage(error: unknown): PairingError {
  if (error instanceof ApiError) {
    if (error.status === 401 || error.code === 'invalid_pairing_code') {
      return new PairingError('invalid_code', 'Kode tidak dikenali. Cek lagi di Pengaturan → Perangkat.');
    }
    if (error.status === 410 || error.code === 'pairing_expired') {
      return new PairingError('expired', 'Kode sudah kedaluwarsa. Buat kode baru di web.');
    }
    if (error.status === 429 || error.code === 'pairing_locked') {
      return new PairingError('locked', 'Terlalu banyak percobaan. Tunggu sebentar lalu coba lagi.');
    }
    return new PairingError('server', error.message);
  }
  return new PairingError('network', 'Tidak bisa menghubungi server. Periksa alamat dan jaringan.');
}

export async function claimPairing(
  server: string,
  code: string,
  deviceName: string,
  options: { fetchImpl?: typeof fetch } = {},
): Promise<{ server: string; claimed: ClaimResponse; deviceName: string }> {
  let base: string;
  try {
    base = validateServerUrl(server);
  } catch (error) {
    throw new PairingError('server_url', (error as Error).message);
  }
  if (!isValidCode(code)) {
    throw new PairingError('invalid_code', 'Kode pairing terdiri dari 6 angka.');
  }
  const client = new ApiClient(base, undefined, { fetchImpl: options.fetchImpl });
  try {
    const claimed = await client.post<ClaimResponse>('/api/v1/device-pairings/claim', {
      code,
      device_name: deviceName.trim().slice(0, 80) || 'Perangkat Android',
    });
    return { server: base, claimed, deviceName: deviceName.trim().slice(0, 80) || 'Perangkat Android' };
  } catch (error) {
    throw pairingMessage(error);
  }
}
