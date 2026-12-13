import { t } from "@/i18n/id";

import { RequestError } from "./http";
import { PlatformError } from "./platform";

const known: Record<number, string> = {
  401: "pair.errorUnauthorized",
  410: "pair.errorExpired",
  429: "pair.errorLimited",
};

/** Turns the claim failure into a sentence a person can act on. */
export function pairErrorMessage(cause: unknown): string {
  if (cause instanceof RequestError) {
    const key = known[cause.status];
    if (key !== undefined) {
      return t(key as Parameters<typeof t>[0]);
    }
    return cause.problem?.message ?? cause.message;
  }
  if (cause instanceof PlatformError) {
    return cause.message;
  }
  return t("pair.errorGeneric");
}

export function normalizeServer(raw: string): string | null {
  const trimmed = raw.trim().replace(/\/+$/, "");
  if (!/^https?:\/\/[^\s/]+/i.test(trimmed)) {
    return null;
  }
  return trimmed;
}
