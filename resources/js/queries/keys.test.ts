import { describe, expect, test } from "bun:test";

import { QueryClient } from "@tanstack/vue-query";

import { invalidateBudgetMonth, invalidateTransactions, keys } from "./keys";

function clientWith(entries: ReadonlyArray<readonly [readonly unknown[], unknown]>): QueryClient {
  const client = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  for (const [key, value] of entries) {
    client.setQueryData(key, value);
  }
  return client;
}

describe("query keys", () => {
  test("month key is scoped by budget and month", () => {
    expect(keys.month("b1", "2026-01")).toEqual(["budget", "b1", "2026-01"]);
    expect(keys.month("b1", "2026-02")).not.toEqual(keys.month("b1", "2026-01"));
  });

  test("assign and move invalidate only the edited month", async () => {
    const client = clientWith([
      [keys.month("b1", "2026-01"), { rta: 1 }],
      [keys.month("b1", "2026-02"), { rta: 2 }],
    ]);
    await invalidateBudgetMonth(client, "b1", "2026-01");
    expect(client.getQueryState(keys.month("b1", "2026-01"))?.isInvalidated).toBe(true);
    expect(client.getQueryState(keys.month("b1", "2026-02"))?.isInvalidated).toBe(false);
  });

  test("a transaction invalidates the ledger, the month, and accounts", async () => {
    const client = clientWith([
      [keys.transactions("b1", { page: 1 }), { items: [] }],
      [keys.month("b1", "2026-01"), { rta: 1 }],
      [keys.accounts("b1"), { items: [] }],
      [keys.month("b1", "2026-02"), { rta: 2 }],
    ]);
    await invalidateTransactions(client, "b1", "2026-01");
    expect(client.getQueryState(keys.transactions("b1", { page: 1 }))?.isInvalidated).toBe(true);
    expect(client.getQueryState(keys.month("b1", "2026-01"))?.isInvalidated).toBe(true);
    expect(client.getQueryState(keys.accounts("b1"))?.isInvalidated).toBe(true);
    expect(client.getQueryState(keys.month("b1", "2026-02"))?.isInvalidated).toBe(false);
  });
});
