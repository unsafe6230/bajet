/**
 * The only place that knows whether the SPA runs in a browser or in Tauri.
 *
 * Browser calls are safe: every command adapter rejects with `PlatformError`
 * carrying code `not_desktop` (or returns the caller's fallback) instead of
 * touching `window.__TAURI__` directly.
 */

export interface AuthSession {
  token: string;
  server: string;
  backend: CredentialBackend;
}

export type CredentialBackend = "keychain" | "file";

export interface PickedPdf {
  name: string;
  bytesBase64: string;
  size: number;
}

export interface PairLink {
  server: string;
  code: string;
}

export interface VersionInfo {
  version: string;
  tauri: string;
}

export interface UpdateInfo {
  enabled: boolean;
  version: string | null;
  notes: string | null;
}

interface TauriInternals {
  invoke?: <T>(command: string, args?: Record<string, unknown>) => Promise<T>;
}

type DesktopWindow = Window & {
  __TAURI_INTERNALS__?: TauriInternals;
  __TAURI__?: {
    core?: { invoke?: <T>(command: string, args?: Record<string, unknown>) => Promise<T> };
    event?: { listen: <T>(event: string, handler: (event: { payload: T }) => void) => Promise<() => void> };
  };
};

export class PlatformError extends Error {
  readonly code: string;

  constructor(code: string, message: string) {
    super(message);
    this.name = "PlatformError";
    this.code = code;
  }
}

export function isDesktop(): boolean {
  if (typeof window === "undefined") {
    return false;
  }
  const candidate = window as DesktopWindow;
  return "__TAURI_INTERNALS__" in candidate || "__TAURI__" in candidate;
}

function invokeFunction(): (<T>(command: string, args?: Record<string, unknown>) => Promise<T>) | undefined {
  if (typeof window === "undefined") {
    return undefined;
  }
  const candidate = window as DesktopWindow;
  return candidate.__TAURI_INTERNALS__?.invoke ?? candidate.__TAURI__?.core?.invoke;
}

function toPlatformError(cause: unknown): PlatformError {
  if (cause instanceof PlatformError) {
    return cause;
  }
  if (typeof cause === "object" && cause !== null) {
    const record = cause as { code?: unknown; message?: unknown };
    const code = typeof record.code === "string" ? record.code : "desktop_error";
    const message = typeof record.message === "string" ? record.message : "Perintah desktop gagal.";
    return new PlatformError(code, message);
  }
  return new PlatformError("desktop_error", typeof cause === "string" ? cause : "Perintah desktop gagal.");
}

export async function invoke<T>(command: string, args: Record<string, unknown> = {}): Promise<T> {
  const call = invokeFunction();
  if (!isDesktop() || call === undefined) {
    throw new PlatformError("not_desktop", "Perintah ini hanya tersedia di aplikasi desktop.");
  }
  try {
    return await call<T>(command, args);
  } catch (cause) {
    throw toPlatformError(cause);
  }
}

async function safeInvoke<T>(command: string, args: Record<string, unknown>, fallback: T): Promise<T> {
  try {
    return await invoke<T>(command, args);
  } catch {
    return fallback;
  }
}

let cached: AuthSession | null | undefined;

export async function ensureSession(force = false): Promise<AuthSession | null> {
  if (!isDesktop()) {
    return null;
  }
  if (force || cached === undefined) {
    cached = await safeInvoke<AuthSession | null>("bajet_auth_load", {}, null);
    if (cached !== null && (cached.token === "" || cached.server === "")) {
      cached = null;
    }
  }
  return cached;
}

export function resetSessionCache(): void {
  cached = undefined;
}

export async function storeToken(token: string, server: string): Promise<CredentialBackend> {
  const result = await invoke<{ backend: CredentialBackend }>("bajet_auth_store", { token, server });
  cached = { token, server, backend: result.backend };
  return result.backend;
}

export async function clearToken(): Promise<void> {
  await safeInvoke<null>("bajet_auth_clear", {}, null);
  cached = null;
}

export async function authHeaders(): Promise<Record<string, string>> {
  const session = await ensureSession();
  return session === null ? {} : { Authorization: `Bearer ${session.token}` };
}

export async function desktopServer(): Promise<string> {
  return (await ensureSession())?.server ?? "";
}

export async function pickPdf(): Promise<PickedPdf | null> {
  if (!isDesktop()) {
    return null;
  }
  return invoke<PickedPdf | null>("bajet_pick_pdf");
}

export async function pickedPdfToFile(picked: PickedPdf): Promise<File> {
  const binary = atob(picked.bytesBase64);
  const bytes = Uint8Array.from(binary, (character) => character.charCodeAt(0));
  return new File([bytes], picked.name, { type: "application/pdf" });
}

export async function openExternal(url: string): Promise<void> {
  await safeInvoke<null>("bajet_open_external", { url }, null);
}

export async function appVersion(): Promise<VersionInfo> {
  return safeInvoke<VersionInfo>("bajet_version", {}, { version: "web", tauri: "" });
}

export async function checkUpdate(): Promise<UpdateInfo> {
  return safeInvoke<UpdateInfo>("bajet_check_update", {}, { enabled: false, version: null, notes: null });
}

export async function takePairLink(): Promise<PairLink | null> {
  if (!isDesktop()) {
    return null;
  }
  return safeInvoke<PairLink | null>("bajet_take_pair_link", {}, null);
}

/**
 * Subscribes to the native deep-link event through the global Tauri bundle
 * (`withGlobalTauri`), so the web build ships no Tauri-only import.
 */
export function onPairLink(handler: (link: PairLink) => void): () => void {
  if (typeof window === "undefined") {
    return () => undefined;
  }
  const listen = (window as DesktopWindow).__TAURI__?.event?.listen;
  if (listen === undefined) {
    return () => undefined;
  }
  let cancelled = false;
  let unlisten: (() => void) | undefined;
  void listen<PairLink>("bajet://pair", (event) => {
    if (!cancelled) {
      handler(event.payload);
    }
  })
    .then((stop) => {
      if (cancelled) {
        stop();
      } else {
        unlisten = stop;
      }
    })
    .catch(() => undefined);
  return () => {
    cancelled = true;
    unlisten?.();
  };
}
