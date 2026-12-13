import * as SecureStore from 'expo-secure-store';

const sessionKey = 'bajet.session';

export type SessionUser = { public_id: string; username: string; display_name: string };
export type SessionBudget = { public_id: string; name: string };

export type Session = {
  server: string;
  token: string;
  deviceId?: string;
  deviceName: string;
  platform: string;
  lastUsedAt: string;
  scopes: string[];
  user: SessionUser;
  budget: SessionBudget;
};

export class SecureStoreUnavailableError extends Error {
  constructor() {
    super('Penyimpanan aman perangkat tidak tersedia.');
    this.name = 'SecureStoreUnavailableError';
  }
}

async function assertAvailable(): Promise<void> {
  try {
    if (!(await SecureStore.isAvailableAsync())) {
      throw new SecureStoreUnavailableError();
    }
  } catch (error) {
    if (error instanceof SecureStoreUnavailableError) {
      throw error;
    }
    throw new SecureStoreUnavailableError();
  }
}

export async function loadSession(): Promise<Session | null> {
  await assertAvailable();
  const raw = await SecureStore.getItemAsync(sessionKey);
  if (!raw) {
    return null;
  }
  try {
    const parsed = JSON.parse(raw) as Session;
    if (!parsed.server || !parsed.token || !parsed.budget?.public_id) {
      return null;
    }
    return parsed;
  } catch {
    return null;
  }
}

export async function saveSession(session: Session): Promise<void> {
  await assertAvailable();
  await SecureStore.setItemAsync(sessionKey, JSON.stringify(session));
}

export async function clearSession(): Promise<void> {
  await assertAvailable();
  await SecureStore.deleteItemAsync(sessionKey);
}

export function touchSession(session: Session): Session {
  return { ...session, lastUsedAt: new Date().toISOString() };
}
