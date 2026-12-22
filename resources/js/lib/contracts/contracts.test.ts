import { describe, expect, test } from "bun:test";

import { csrfHeaders, readCookie } from "../csrf";
import { loginResponseSchema, setupStatusSchema, setupResultSchema } from "./auth";
import { errorEnvelopeSchema } from "./error";
import { healthSchema, readySchema } from "./health";
import { categoryGroupListSchema, transferResultSchema } from "./ledger";
import { meSchema } from "./me";
import { calendarSchema, reminderListSchema } from "./reminders";
import { adminSiteSettingsSchema, publicAuthProvidersSchema } from "./site";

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

test("transfer result has items without page", () => {
  const parsed = transferResultSchema.parse({ items: [] });
  expect(parsed.items).toEqual([]);
});

test("category group reorder result is a group list", () => {
  const parsed = categoryGroupListSchema.parse({
    items: [{ public_id: "g1", name: "Rumah", sort_order: 0, is_hidden: false, is_locked: false }],
    page: { page: 1, per_page: 1, total: 1, has_next: false },
  });
  expect(parsed.items[0]?.public_id).toBe("g1");
});

test("reminder list and calendar accept the server payload", () => {
  const reminder = {
    public_id: "rem_1",
    title: "Ganti oli",
    notes: "",
    due_on: "2026-12-20",
    recurrence: "monthly" as const,
    repeat_every: 6,
    lead_days: 7,
    amount: "250000.00",
    category_public_id: null,
    category_name: null,
    is_active: true,
    last_done_on: null,
    completed_at: null,
  };
  expect(
    reminderListSchema.parse({ items: [reminder], page: { page: 1, per_page: 1, total: 1, has_next: false } }).items[0]
      ?.title,
  ).toBe("Ganti oli");
  const calendar = calendarSchema.parse({
    from: "2026-12-01",
    to: "2026-12-31",
    reminders: [{ ...reminder, date: "2026-12-20" }],
    schedules: [],
  });
  expect(calendar.reminders[0]?.date).toBe("2026-12-20");
});

test("site settings expose provider readiness without secrets", () => {
  const provider = {
    enabled: true,
    client_id: "client",
    scopes: "openid email",
    has_client_secret: true,
    has_private_key: false,
    redirect_url: "https://bajet.test/api/v1/auth/oauth/oidc/callback",
  };
  const parsed = adminSiteSettingsSchema.parse({
    public_registration: true,
    providers: { oidc: provider, google: provider, apple: provider },
  });
  expect(parsed.public_registration).toBe(true);
  expect(
    publicAuthProvidersSchema.parse({ public_registration: false, providers: [{ id: "apple" }] }).providers[0]?.id,
  ).toBe("apple");
});
