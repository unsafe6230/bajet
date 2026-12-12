import { describe, expect, test } from "bun:test";

import { csrfHeaders, readCookie } from "../csrf";
import { loginResponseSchema, setupStatusSchema, setupResultSchema } from "./auth";
import { errorEnvelopeSchema } from "./error";
import { healthSchema, readySchema } from "./health";
import { meSchema } from "./me";

describe("contracts", () => {
  test("health accepts the server payload", () => {
    expect(healthSchema.parse({ status: "ok", version: "dev" }).status).toBe("ok");
  });

  test("ready rejects an unknown status", () => {
    expect(readySchema.safeParse({ status: "starting", checks: {} }).success).toBe(false);
  });

  test("me reads snake_case fields and the default budget", () => {
    const parsed = meSchema.parse({
      user: { public_id: "u1", username: "budi", display_name: "Budi", locale: "id", is_admin: true },
      default_budget_public_id: "b1",
    });
    expect(parsed.default_budget_public_id).toBe("b1");
  });

  test("setup status and result", () => {
    expect(setupStatusSchema.parse({ required: true }).required).toBe(true);
    const result = setupResultSchema.parse({
      user: { public_id: "u1", username: "budi", display_name: "Budi" },
      budget: {
        public_id: "b1",
        name: "Rumah",
        currency: "IDR",
        timezone: "Asia/Jakarta",
        first_month: "2026-08",
        role: "owner",
      },
    });
    expect(result.budget.role).toBe("owner");
  });

  test("login response carries the user and an optional token", () => {
    const parsed = loginResponseSchema.parse({
      user: { public_id: "u1", username: "budi", display_name: "Budi", locale: "id", is_admin: false },
    });
    expect(parsed.token).toBeUndefined();
  });

  test("error envelope keeps the machine code", () => {
    const parsed = errorEnvelopeSchema.parse({ error: { code: "unauthorized", message: "Sesi tidak ditemukan." } });
    expect(parsed.error.code).toBe("unauthorized");
  });

  test("csrf header is read from the cookie", () => {
    expect(readCookie("bajet_csrf", "bajet_csrf=abc; other=1")).toBe("abc");
    expect(csrfHeaders("bajet_csrf=abc")).toEqual({ "X-CSRF-Token": "abc" });
    expect(csrfHeaders("other=1")).toEqual({});
  });
});
