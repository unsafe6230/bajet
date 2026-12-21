import { z } from "zod";

import { activeBudgetId } from "./activeBudget";
import { errorEnvelopeSchema, type Problem } from "./contracts/error";
import { csrfHeaders } from "./csrf";
import { authHeaders, desktopServer, isDesktop, PlatformError } from "./platform";

export class RequestError extends Error {
  readonly status: number;
  readonly problem?: Problem;

  constructor(message: string, status: number, problem?: Problem) {
    super(message);
    this.name = "RequestError";
    this.status = status;
    this.problem = problem;
  }
}

export interface RequestJsonOptions {
  method?: "GET" | "POST" | "PUT" | "PATCH" | "DELETE";
  body?: unknown;
  headers?: Record<string, string>;
  signal?: AbortSignal;
}

async function parsePayload(response: Response): Promise<unknown> {
  if (response.status === 204) {
    return undefined;
  }
  const text = await response.text();
  if (!text) {
    return undefined;
  }
  try {
    return JSON.parse(text);
  } catch {
    return undefined;
  }
}

function failure(status: number, payload: unknown): RequestError {
  const parsed = errorEnvelopeSchema.safeParse(payload);
  const problem = parsed.success ? parsed.data.error : undefined;
  return new RequestError(problem?.message ?? `Request failed (${status}).`, status, problem);
}

export function joinUrl(base: string, path: string): string {
  return `${base.replace(/\/+$/, "")}/${path.replace(/^\/+/, "")}`;
}

async function requestUrl(path: string, base?: string): Promise<string> {
  if (base !== undefined) {
    return joinUrl(base, path);
  }
  if (!isDesktop()) {
    return path;
  }
  const server = await desktopServer();
  if (server === "") {
    throw new RequestError("Server belum diatur.", 0);
  }
  return joinUrl(server, path);
}

type AuthMode = "web" | "desktop" | "anonymous";

interface Target {
  base: string | undefined;
  mode: AuthMode;
}

async function requestHeaders(
  method: string,
  options: RequestJsonOptions,
  mode: AuthMode,
): Promise<Record<string, string>> {
  const headers: Record<string, string> = { Accept: "application/json", ...options.headers };
  const activeBudget = activeBudgetId();
  if (activeBudget !== "") {
    headers["X-Budget-Id"] = activeBudget;
  }
  if (mode === "desktop") {
    Object.assign(headers, await authHeaders());
  }
  if (mode === "web" && method !== "GET") {
    Object.assign(headers, csrfHeaders());
  }
  return headers;
}

function credentials(): RequestCredentials {
  return isDesktop() ? "omit" : "same-origin";
}

async function requestJsonInternal<T>(
  path: string,
  schema: z.ZodType<T>,
  options: RequestJsonOptions,
  target: Target,
): Promise<T> {
  const method = options.method ?? (options.body === undefined ? "GET" : "POST");
  const headers = await requestHeaders(method, options, target.mode);
  const body = options.body === undefined ? undefined : JSON.stringify(options.body);
  if (body !== undefined && headers["Content-Type"] === undefined) {
    headers["Content-Type"] = "application/json";
  }

  const url = await requestUrl(path, target.base);
  const response = await fetch(url, { method, headers, body, credentials: credentials(), signal: options.signal });

  const payload = await parsePayload(response);
  if (!response.ok) {
    throw failure(response.status, payload);
  }
  if (response.status === 204) {
    return undefined as T;
  }
  return schema.parse(payload);
}

/**
 * Same-origin JSON request: validates the payload and turns a non-2xx response
 * into `RequestError`.
 *
 * Web keeps the session cookie and double-submit CSRF header. Desktop sends the
 * device token from the OS keychain and never touches cookies or CSRF.
 */
export async function requestJson<T>(path: string, schema: z.ZodType<T>, options: RequestJsonOptions = {}): Promise<T> {
  return requestJsonInternal(path, schema, options, { base: undefined, mode: isDesktop() ? "desktop" : "web" });
}

/** Claim pairing before any token exists; the caller supplies the server. */
export async function requestJsonAt<T>(
  server: string,
  path: string,
  schema: z.ZodType<T>,
  options: RequestJsonOptions = {},
): Promise<T> {
  return requestJsonInternal(path, schema, options, { base: server, mode: "anonymous" });
}

/** Multipart request for uploads; JSON requests still use requestJson. */
export async function requestMultipart<T>(path: string, schema: z.ZodType<T>, form: FormData): Promise<T> {
  const headers = await requestHeaders("POST", {}, isDesktop() ? "desktop" : "web");
  const url = await requestUrl(path);
  const response = await fetch(url, { method: "POST", headers, body: form, credentials: credentials() });
  const payload = await parsePayload(response);
  if (!response.ok) {
    throw failure(response.status, payload);
  }
  return schema.parse(payload);
}

export function isPlatformError(cause: unknown): cause is PlatformError {
  return cause instanceof PlatformError;
}
