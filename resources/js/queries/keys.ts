import type { QueryClient } from "@tanstack/vue-query";

export interface TransactionFilters {
  account?: string;
  category?: string;
  month?: string;
  state?: string;
  q?: string;
  page?: number;
}

export const keys = {
  me: ["me"] as const,
  budgets: ["budgets"] as const,
  budget: (budgetId: string) => ["budget", budgetId] as const,
  month: (budgetId: string, month: string) => ["budget", budgetId, month] as const,
  transactions: (budgetId: string, filters: TransactionFilters = {}) => ["transactions", budgetId, filters] as const,
  accounts: (budgetId: string) => ["accounts", budgetId] as const,
  categories: (budgetId: string) => ["categories", budgetId] as const,
  payees: (budgetId: string) => ["payees", budgetId] as const,
  targets: (budgetId: string) => ["targets", budgetId] as const,
  members: (budgetId: string) => ["members", budgetId] as const,
  devices: ["devices"] as const,
  pairings: ["device-pairings"] as const,
  audit: (action: string, page: number) => ["audit", action, page] as const,
  imports: (budgetId: string, page = 1) => ["imports", budgetId, page] as const,
  import: (budgetId: string, id: string) => ["import", budgetId, id] as const,
  importRows: (budgetId: string, id: string, filters: object = {}) => ["import-rows", budgetId, id, filters] as const,
  attachments: (budgetId: string, page = 1) => ["attachments", budgetId, page] as const,
  backup: ["backup"] as const,
  undo: (budgetId: string) => ["undo", budgetId] as const,
  reminders: (budgetId: string) => ["reminders", budgetId] as const,
  calendar: (budgetId: string, from: string, to: string) => ["calendar", budgetId, from, to] as const,
};

/** Assign, move, snooze, and target edits all change the month view. */
export async function invalidateBudgetMonth(client: QueryClient, budgetId: string, month: string): Promise<void> {
  await client.invalidateQueries({ queryKey: keys.month(budgetId, month) });
}

/** A transaction changes the month columns and the account balances. */
export async function invalidateTransactions(client: QueryClient, budgetId: string, month: string): Promise<void> {
  await Promise.all([
    client.invalidateQueries({ queryKey: ["transactions", budgetId] }),
    client.invalidateQueries({ queryKey: keys.month(budgetId, month) }),
    client.invalidateQueries({ queryKey: keys.accounts(budgetId) }),
  ]);
}
