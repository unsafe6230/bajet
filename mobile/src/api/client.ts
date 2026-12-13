export class ApiError extends Error {
  status: number;
  code: string;
  field?: string;

  constructor(status: number, code: string, message: string, field?: string) {
    super(message);
    this.name = 'ApiError';
    this.status = status;
    this.code = code;
    this.field = field;
  }
}

type FetchLike = typeof fetch;

type ClientOptions = {
  fetchImpl?: FetchLike;
  onUnauthorized?: () => void;
};

export const baseUrlPattern = /^https?:\/\/[^/\s?#]+(?::\d{1,5})?$/i;

/** Accepts http(s)://host[:port] and returns it without a trailing slash. */
export function validateServerUrl(raw: string): string {
  const trimmed = raw.trim().replace(/\/+$/, '');
  if (!baseUrlPattern.test(trimmed)) {
    throw new Error('Alamat server harus http://host atau https://host, tanpa path.');
  }
  let parsed: URL;
  try {
    parsed = new URL(trimmed);
  } catch {
    throw new Error('Alamat server tidak valid.');
  }
  if (parsed.protocol !== 'http:' && parsed.protocol !== 'https:') {
    throw new Error('Alamat server harus http atau https.');
  }
  if ((parsed.pathname && parsed.pathname !== '/') || parsed.search || parsed.hash) {
    throw new Error('Alamat server tidak boleh memuat path, query, atau fragmen.');
  }
  return `${parsed.protocol}//${parsed.host}`;
}

function errorFields(body: unknown): { code: string; message: string; field?: string } {
  if (body && typeof body === 'object' && 'error' in body) {
    const error = (body as { error?: { code?: unknown; message?: unknown; field?: unknown } }).error;
    if (error && typeof error.code === 'string' && typeof error.message === 'string') {
      return {
        code: error.code,
        message: error.message,
        field: typeof error.field === 'string' ? error.field : undefined,
      };
    }
  }
  return { code: 'http_error', message: 'Permintaan gagal.' };
}

let unauthorizedHandler: (() => void) | undefined;

export function setUnauthorizedHandler(handler: (() => void) | undefined): void {
  unauthorizedHandler = handler;
}

export function describeApiError(error: unknown): string {
  if (!(error instanceof ApiError)) {
    return 'Tidak bisa menghubungi server. Periksa jaringan.';
  }
  if (error.status === 403 && error.code === 'insufficient_scope') {
    return 'Perangkat ini hanya bisa melihat.';
  }
  if (error.status === 403 && error.code === 'session_required') {
    return 'Aksi ini hanya bisa dari web.';
  }
  if (error.status === 429) {
    return 'Terlalu banyak percobaan. Coba lagi nanti.';
  }
  if (error.status === 401) {
    return 'Sesi perangkat berakhir. Hubungkan ulang.';
  }
  return error.message || 'Permintaan gagal.';
}

export class ApiClient {
  readonly server: string;
  private readonly token?: string;
  private readonly fetchImpl: FetchLike;
  private readonly onUnauthorized?: () => void;

  constructor(server: string, token?: string, options: ClientOptions = {}) {
    this.server = validateServerUrl(server);
    this.token = token;
    this.fetchImpl = options.fetchImpl ?? fetch;
    this.onUnauthorized = options.onUnauthorized;
  }

  async request<T>(path: string, init: RequestInit = {}): Promise<T> {
    const headers: Record<string, string> = {
      Accept: 'application/json',
      ...(init.headers as Record<string, string> | undefined),
    };
    if (this.token) {
      headers.Authorization = `Bearer ${this.token}`;
    }
    let response: Response;
    try {
      response = await this.fetchImpl(`${this.server}${path}`, { ...init, headers });
    } catch (cause) {
      console.warn('bajet fetch failed', this.server + path, cause);
      throw new ApiError(0, 'network', (cause as Error)?.message || 'Jaringan tidak tersedia.');
    }
    const text = await response.text();
    let body: unknown = undefined;
    if (text) {
      try {
        body = JSON.parse(text);
      } catch {
        body = undefined;
      }
    }
    if (!response.ok) {
      const fields = errorFields(body);
      if (response.status === 401 && this.token) {
        (this.onUnauthorized ?? unauthorizedHandler)?.();
      }
      throw new ApiError(response.status, fields.code, fields.message, fields.field);
    }
    return body as T;
  }

  get<T>(path: string): Promise<T> {
    return this.request<T>(path, { method: 'GET' });
  }

  post<T>(path: string, body?: unknown): Promise<T> {
    return this.request<T>(path, {
      method: 'POST',
      headers: body === undefined ? undefined : { 'Content-Type': 'application/json' },
      body: body === undefined ? undefined : JSON.stringify(body),
    });
  }

  put<T>(path: string, body: unknown): Promise<T> {
    return this.request<T>(path, {
      method: 'PUT',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify(body),
    });
  }

  patch<T>(path: string, body: unknown): Promise<T> {
    return this.request<T>(path, {
      method: 'PATCH',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify(body),
    });
  }

  delete<T = void>(path: string): Promise<T> {
    return this.request<T>(path, { method: 'DELETE' });
  }

  async upload<T>(path: string, form: FormData): Promise<T> {
    return this.request<T>(path, { method: 'POST', body: form });
  }
}
