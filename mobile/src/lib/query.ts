import { QueryClient } from '@tanstack/react-query';

export const staleTime = 30_000;

export function createQueryClient(): QueryClient {
  return new QueryClient({
    defaultOptions: {
      queries: { staleTime, retry: 1 },
      mutations: { retry: 0 },
    },
  });
}

export const queryKeys = {
  month: (budgetId: string, month: string) => ['month', budgetId, month] as const,
  transactions: (budgetId: string, month: string, q: string) =>
    ['transactions', budgetId, month, q] as const,
  imports: (budgetId: string) => ['imports', budgetId] as const,
  importDetail: (budgetId: string, id: string) => ['import', budgetId, id] as const,
  accounts: (budgetId: string) => ['accounts', budgetId] as const,
  categories: (budgetId: string) => ['categories', budgetId] as const,
  payees: (budgetId: string) => ['payees', budgetId] as const,
};
