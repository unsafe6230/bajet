import type { ApiClient } from './client';
import type {
  Account,
  Category,
  CategoryList,
  Payee,
  Transaction,
  TransactionList,
} from './types';

type ListPage<T> = { items: T[]; page: { page: number; per_page: number; total: number; has_next: boolean } };

export async function listAccounts(client: ApiClient, budgetId: string): Promise<Account[]> {
  const data = await client.get<ListPage<Account>>(`/api/v1/budgets/${budgetId}/accounts?per_page=200`);
  return data.items;
}

export async function listCategories(client: ApiClient, budgetId: string): Promise<Category[]> {
  const data = await client.get<CategoryList>(`/api/v1/budgets/${budgetId}/categories?per_page=200`);
  return data.items;
}

export async function listPayees(client: ApiClient, budgetId: string): Promise<Payee[]> {
  const data = await client.get<ListPage<Payee>>(`/api/v1/budgets/${budgetId}/payees?per_page=200`);
  return data.items;
}

export function createPayee(client: ApiClient, budgetId: string, name: string): Promise<Payee> {
  return client.post<Payee>(`/api/v1/budgets/${budgetId}/payees`, { name });
}

export type TransactionQuery = { month: string; q: string; page: number; perPage?: number };

export function listTransactions(
  client: ApiClient,
  budgetId: string,
  query: TransactionQuery,
): Promise<TransactionList> {
  const params = new URLSearchParams({
    month: query.month,
    page: String(query.page),
    per_page: String(query.perPage ?? 50),
  });
  if (query.q.trim()) {
    params.set('q', query.q.trim());
  }
  return client.get<TransactionList>(`/api/v1/budgets/${budgetId}/transactions?${params.toString()}`);
}

export type CreateTransactionInput = {
  accountId: string;
  payeeName: string;
  categoryId: string | null;
  occurredOn: string;
  amount: string;
  memo: string;
  state: 'uncleared' | 'cleared';
};

async function resolvePayee(
  client: ApiClient,
  budgetId: string,
  payees: Payee[],
  name: string,
): Promise<string | undefined> {
  const trimmed = name.trim();
  if (!trimmed) {
    return undefined;
  }
  const existing = payees.find((payee) => payee.name.toLowerCase() === trimmed.toLowerCase());
  if (existing) {
    return existing.public_id;
  }
  const created = await createPayee(client, budgetId, trimmed);
  return created.public_id;
}

export async function createTransaction(
  client: ApiClient,
  budgetId: string,
  payees: Payee[],
  input: CreateTransactionInput,
): Promise<Transaction> {
  const payeeId = await resolvePayee(client, budgetId, payees, input.payeeName);
  return client.post<Transaction>(`/api/v1/budgets/${budgetId}/transactions`, {
    account_public_id: input.accountId,
    payee_public_id: payeeId,
    category_public_id: input.categoryId ?? undefined,
    occurred_on: input.occurredOn,
    amount: input.amount,
    memo: input.memo,
    state: input.state,
  });
}
