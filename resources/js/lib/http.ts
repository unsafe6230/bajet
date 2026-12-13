import { z } from "zod";

import { errorEnvelopeSchema, type Problem } from "./contracts/error";
import { csrfHeaders } from "./csrf";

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

/**
 * Same-origin JSON request: validates the payload and turns a non-2xx response
 * into `RequestError`.
 */
export async function requestJson<T>(path: string, schema: z.ZodType<T>, options: RequestJsonOptions = {}): Promise<T> {
  const method = options.method ?? (options.body === undefined ? "GET" : "POST");
  const headers: Record<string, string> = { Accept: "application/json", ...options.headers };
  if (method !== "GET") {
    Object.assign(headers, csrfHeaders());
  }
  const body = options.body === undefined ? undefined : JSON.stringify(options.body);
  if (body !== undefined && headers["Content-Type"] === undefined) {
    headers["Content-Type"] = "application/json";
  }

  const response = await fetch(path, { method, headers, body, credentials: "same-origin", signal: options.signal });

  const payload = await parsePayload(response);
  if (!response.ok) {
    throw failure(response.status, payload);
  }
  if (response.status === 204) {
    return undefined as T;
  }
  return schema.parse(payload);
}

/** Multipart request for uploads; JSON requests still use requestJson. */
export async function requestMultipart<T>(path: string, schema: z.ZodType<T>, form: FormData): Promise<T> {
  const headers: Record<string, string> = { Accept: "application/json", ...csrfHeaders() };
  const response = await fetch(path, { method: "POST", headers, body: form, credentials: "same-origin" });
  const payload = await parsePayload(response);
  if (!response.ok) {
    throw failure(response.status, payload);
  }
  return schema.parse(payload);
}
