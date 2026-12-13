import type { ApiClient } from './client';
import type { MonthView } from './types';

export function getMonth(client: ApiClient, budgetId: string, month: string): Promise<MonthView> {
  return client.get<MonthView>(`/api/v1/budgets/${budgetId}/months/${month}`);
}

export function assign(
  client: ApiClient,
  budgetId: string,
  month: string,
  categoryId: string,
  amount: string,
): Promise<MonthView> {
  return client.put<MonthView>(`/api/v1/budgets/${budgetId}/months/${month}/assignments`, {
    items: [{ category_id: categoryId, amount_minor: amount }],
  });
}

export function moveMoney(
  client: ApiClient,
  budgetId: string,
  month: string,
  fromCategoryId: string,
  toCategoryId: string,
  amount: string,
): Promise<MonthView> {
  return client.post<MonthView>(`/api/v1/budgets/${budgetId}/months/${month}/move`, {
    from_category_id: fromCategoryId,
    to_category_id: toCategoryId,
    amount_minor: amount,
  });
}
