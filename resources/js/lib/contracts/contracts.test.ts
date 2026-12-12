import { describe, expect, test } from "bun:test";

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

  test("me reads snake_case fields", () => {
    const parsed = meSchema.parse({ user: { public_id: "u1", username: "budi", display_name: "Budi" } });
    expect(parsed.user.display_name).toBe("Budi");
  });

  test("error envelope keeps the machine code", () => {
    const parsed = errorEnvelopeSchema.parse({ error: { code: "unauthorized", message: "Sesi tidak ditemukan." } });
    expect(parsed.error.code).toBe("unauthorized");
  });
});
