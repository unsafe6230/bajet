import { meSchema, type Me } from "./contracts/me";
import { requestJson } from "./http";

let pending: Promise<Me | null> | null = null;

async function load(): Promise<Me | null> {
  try {
    return await requestJson("/api/v1/me", meSchema);
  } catch {
    return null;
  }
}

/** One /me lookup per navigation burst; reset after login, setup, or logout. */
export function session(): Promise<Me | null> {
  pending ??= load();
  return pending;
}

export function resetSession(): void {
  pending = null;
}
