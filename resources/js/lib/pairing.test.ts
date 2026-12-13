import { describe, expect, test } from "bun:test";

import { t } from "@/i18n/id";

import { RequestError } from "./http";
import { normalizeServer, pairErrorMessage } from "./pairing";

describe("pairErrorMessage", () => {
  test("explains a used or unknown code", () => {
    expect(pairErrorMessage(new RequestError("nope", 401))).toBe(t("pair.errorUnauthorized"));
  });

  test("explains an expired code", () => {
    expect(pairErrorMessage(new RequestError("gone", 410))).toBe(t("pair.errorExpired"));
  });

  test("explains rate limiting", () => {
    expect(pairErrorMessage(new RequestError("slow down", 429))).toBe(t("pair.errorLimited"));
  });

  test("falls back to a generic sentence for unknown failures", () => {
    expect(pairErrorMessage(new Error("boom"))).toBe(t("pair.errorGeneric"));
  });
});

describe("normalizeServer", () => {
  test("accepts http and https without a trailing slash", () => {
    expect(normalizeServer("https://bajet.example/")).toBe("https://bajet.example");
    expect(normalizeServer(" http://localhost:8080 ")).toBe("http://localhost:8080");
  });

  test("rejects anything that is not an http origin", () => {
    expect(normalizeServer("localhost:8080")).toBeNull();
    expect(normalizeServer("ftp://bajet.example")).toBeNull();
    expect(normalizeServer("http://")).toBeNull();
  });
});
