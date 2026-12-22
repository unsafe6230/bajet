import { useToast } from "@nuxt/ui/composables/useToast";
import { useMutation, useQuery, useQueryClient } from "@tanstack/vue-query";
import { computed, toValue, type MaybeRefOrGetter } from "vue";
import { z } from "zod";

import type { MonthView } from "@/lib/contracts/budget";
import {
  accountListSchema,
  categoryGroupListSchema,
  categoryListSchema,
  payeeListSchema,
  reconciliationSchema,
  transactionListSchema,
  transferResultSchema,
  type CategoryGroupList,
  type CategoryList,
  type Transaction,
} from "@/lib/contracts/ledger";
import {
  auditListSchema,
  createdDeviceSchema,
  deviceListSchema,
  memberListSchema,
  pairingCreatedSchema,
  pairingListSchema,
} from "@/lib/contracts/settings";
import { RequestError, requestJson } from "@/lib/http";

import { invalidateTransactions, keys, type TransactionFilters } from "./keys";

function errorMessage(cause: unknown): string {
  return cause instanceof RequestError ? (cause.problem?.message ?? cause.message) : String(cause);
}

export function useAccountsQuery(budgetId: MaybeRefOrGetter<string>) {
  return useQuery({
    queryKey: computed(() => keys.accounts(toValue(budgetId))),
    queryFn: () => requestJson(`/api/v1/budgets/${toValue(budgetId)}/accounts?per_page=200`, accountListSchema),
    enabled: () => toValue(budgetId).length > 0,
  });
}

export function useCategoriesQuery(budgetId: MaybeRefOrGetter<string>) {
  return useQuery({
    queryKey: computed(() => keys.categories(toValue(budgetId))),
    queryFn: () => requestJson(`/api/v1/budgets/${toValue(budgetId)}/categories?per_page=200`, categoryListSchema),
    enabled: () => toValue(budgetId).length > 0,
  });
}

export function usePayeesQuery(budgetId: MaybeRefOrGetter<string>) {
  return useQuery({
    queryKey: computed(() => keys.payees(toValue(budgetId))),
    queryFn: () => requestJson(`/api/v1/budgets/${toValue(budgetId)}/payees?per_page=200`, payeeListSchema),
    enabled: () => toValue(budgetId).length > 0,
  });
}

function transactionQuery(filters: TransactionFilters): string {
  const params = new URLSearchParams();
  if (filters.account) {
    params.set("account_id", filters.account);
  }
  if (filters.category) {
    params.set("category_id", filters.category);
  }
  if (filters.month) {
    params.set("month", filters.month);
  }
  if (filters.state) {
    params.set("state", filters.state);
  }
  if (filters.q) {
    params.set("q", filters.q);
  }
  params.set("page", String(filters.page ?? 1));
  params.set("per_page", "50");
  return params.toString();
}

export function useTransactionsQuery(
  budgetId: MaybeRefOrGetter<string>,
  filters: MaybeRefOrGetter<TransactionFilters>,
) {
  return useQuery({
    queryKey: computed(() => keys.transactions(toValue(budgetId), toValue(filters))),
    queryFn: () =>
      requestJson(
        `/api/v1/budgets/${toValue(budgetId)}/transactions?${transactionQuery(toValue(filters))}`,
        transactionListSchema,
      ),
    enabled: () => toValue(budgetId).length > 0,
  });
}

export interface TransactionBody {
  account_public_id: string;
  payee_public_id?: string;
  category_public_id?: string;
  occurred_on: string;
  amount: string;
  memo?: string;
  state?: string;
  splits?: { category_public_id: string; amount: string; memo?: string }[];
}

export function useCreateTransactionMutation() {
  const client = useQueryClient();
  const toast = useToast();
  return useMutation({
    mutationFn: (variables: { budgetId: string; month: string; body: TransactionBody }) =>
      requestJson<Transaction>(
        `/api/v1/budgets/${variables.budgetId}/transactions`,
        transactionListSchema.shape.items.element,
        { method: "POST", body: variables.body },
      ),
    onError: (cause) => toast.add({ title: errorMessage(cause), color: "error", duration: 5000 }),
    onSuccess: (_data, variables) => invalidateTransactions(client, variables.budgetId, variables.month),
  });
}

export interface UpdateTransactionVariables {
  budgetId: string;
  month: string;
  monthAfter?: string;
  transactionId: string;
  body: Partial<TransactionBody>;
}

export function useUpdateTransactionMutation() {
  const client = useQueryClient();
  const toast = useToast();
  return useMutation({
    mutationFn: (variables: UpdateTransactionVariables) =>
      requestJson<Transaction>(
        `/api/v1/budgets/${variables.budgetId}/transactions/${variables.transactionId}`,
        transactionListSchema.shape.items.element,
        { method: "PATCH", body: variables.body },
      ),
    onError: (cause) => toast.add({ title: errorMessage(cause), color: "error", duration: 5000 }),
    onSuccess: async (_data, variables) => {
      await invalidateTransactions(client, variables.budgetId, variables.month);
      if (variables.monthAfter && variables.monthAfter !== variables.month) {
        await client.invalidateQueries({ queryKey: keys.month(variables.budgetId, variables.monthAfter) });
      }
    },
  });
}

export function useDeleteTransactionMutation() {
  const client = useQueryClient();
  const toast = useToast();
  return useMutation({
    mutationFn: (variables: { budgetId: string; month: string; transactionId: string }) =>
      requestJson(
        `/api/v1/budgets/${variables.budgetId}/transactions/${variables.transactionId}`,
        transactionListSchema,
        { method: "DELETE" },
      ),
    onError: (cause) => toast.add({ title: errorMessage(cause), color: "error", duration: 5000 }),
    onSuccess: (_data, variables) => invalidateTransactions(client, variables.budgetId, variables.month),
  });
}

export interface TransferBody {
  from_account_public_id: string;
  to_account_public_id: string;
  amount: string;
  occurred_on: string;
  memo?: string;
  category_public_id?: string;
}

export function useTransferMutation() {
  const client = useQueryClient();
  const toast = useToast();
  return useMutation({
    mutationFn: (variables: { budgetId: string; month: string; body: TransferBody }) =>
      requestJson(`/api/v1/budgets/${variables.budgetId}/transactions/transfers`, transferResultSchema, {
        method: "POST",
        body: variables.body,
      }),
    onError: (cause) => toast.add({ title: errorMessage(cause), color: "error", duration: 5000 }),
    onSuccess: (_data, variables) => invalidateTransactions(client, variables.budgetId, variables.month),
  });
}

export function useCreateAccountMutation() {
  const client = useQueryClient();
  const toast = useToast();
  return useMutation({
    mutationFn: (variables: { budgetId: string; body: Record<string, unknown> }) =>
      requestJson(`/api/v1/budgets/${variables.budgetId}/accounts`, accountListSchema.shape.items.element, {
        method: "POST",
        body: variables.body,
      }),
    onError: (cause) => toast.add({ title: errorMessage(cause), color: "error", duration: 5000 }),
    onSuccess: (_data, variables) => client.invalidateQueries({ queryKey: keys.accounts(variables.budgetId) }),
  });
}

export function useUpdateAccountMutation() {
  const client = useQueryClient();
  const toast = useToast();
  return useMutation({
    mutationFn: (variables: { budgetId: string; accountId: string; body: Record<string, unknown> }) =>
      requestJson(
        `/api/v1/budgets/${variables.budgetId}/accounts/${variables.accountId}`,
        accountListSchema.shape.items.element,
        { method: "PATCH", body: variables.body },
      ),
    onError: (cause) => toast.add({ title: errorMessage(cause), color: "error", duration: 5000 }),
    onSuccess: (_data, variables) => client.invalidateQueries({ queryKey: keys.accounts(variables.budgetId) }),
  });
}

export function useReconcileMutation() {
  const client = useQueryClient();
  const toast = useToast();
  return useMutation({
    mutationFn: (variables: { budgetId: string; accountId: string; statementBalance: string; reconciledOn: string }) =>
      requestJson(
        `/api/v1/budgets/${variables.budgetId}/accounts/${variables.accountId}/reconciliations`,
        reconciliationSchema,
        {
          method: "POST",
          body: { statement_balance: variables.statementBalance, reconciled_on: variables.reconciledOn },
        },
      ),
    onError: (cause) => toast.add({ title: errorMessage(cause), color: "error", duration: 5000 }),
    onSuccess: (_data, variables) => {
      void client.invalidateQueries({ queryKey: keys.accounts(variables.budgetId) });
      void client.invalidateQueries({ queryKey: ["transactions", variables.budgetId] });
    },
  });
}

export interface ReorderVariables {
  budgetId: string;
  month: string;
  ids: string[];
}

export interface CategoryReorderItem {
  id: string;
  groupId: string;
}

export interface ReorderCategoryVariables {
  budgetId: string;
  month: string;
  items: CategoryReorderItem[];
}

function reorderGroups(groups: CategoryList["groups"], ids: string[]): CategoryList["groups"] {
  const byId = new Map(groups.map((group) => [group.public_id, group]));
  return ids.flatMap((id, index) => {
    const group = byId.get(id);
    return group ? [{ ...group, sort_order: index }] : [];
  });
}

function reorderMonthGroups(groups: MonthView["groups"], ids: string[]): MonthView["groups"] {
  const byId = new Map(groups.map((group) => [group.id, group]));
  return ids.flatMap((id, index) => {
    const group = byId.get(id);
    return group ? [{ ...group, sort_order: index }] : [];
  });
}

function reorderCategoriesInGroups(groups: MonthView["groups"], items: CategoryReorderItem[]): MonthView["groups"] {
  const byId = new Map(groups.flatMap((group) => group.categories.map((category) => [category.id, category])));
  const byGroup = new Map<string, MonthView["groups"][number]["categories"]>();
  for (const item of items) {
    const category = byId.get(item.id);
    if (!category) {
      continue;
    }
    const list = byGroup.get(item.groupId) ?? [];
    list.push(category);
    byGroup.set(item.groupId, list);
  }
  return groups.map((group) => ({ ...group, categories: byGroup.get(group.id) ?? [] }));
}

function reorderCategoryList(list: CategoryList, items: CategoryReorderItem[]): CategoryList {
  const byId = new Map(list.items.map((category) => [category.public_id, category]));
  const groupNames = new Map(list.groups.map((group) => [group.public_id, group.name]));
  const nextOrder = new Map<string, number>();
  const nextItems = items.flatMap((entry) => {
    const category = byId.get(entry.id);
    if (!category) {
      return [];
    }
    const order = nextOrder.get(entry.groupId) ?? 0;
    nextOrder.set(entry.groupId, order + 1);
    return [
      {
        ...category,
        group_public_id: entry.groupId,
        group_name: groupNames.get(entry.groupId) ?? category.group_name,
        sort_order: order,
      },
    ];
  });
  return { ...list, items: nextItems };
}

export function useReorderGroupsMutation() {
  const client = useQueryClient();
  const toast = useToast();
  return useMutation({
    mutationFn: (variables: ReorderVariables) =>
      requestJson<CategoryGroupList>(
        `/api/v1/budgets/${variables.budgetId}/category-groups/order`,
        categoryGroupListSchema,
        { method: "PUT", body: { ids: variables.ids } },
      ),
    onMutate: async (variables) => {
      await client.cancelQueries({ queryKey: keys.categories(variables.budgetId) });
      const previousCategories = client.getQueryData<CategoryList>(keys.categories(variables.budgetId));
      const previousMonth = client.getQueryData<MonthView>(keys.month(variables.budgetId, variables.month));
      if (previousCategories) {
        client.setQueryData(keys.categories(variables.budgetId), {
          ...previousCategories,
          groups: reorderGroups(previousCategories.groups, variables.ids),
        });
      }
      if (previousMonth) {
        client.setQueryData(keys.month(variables.budgetId, variables.month), {
          ...previousMonth,
          groups: reorderMonthGroups(previousMonth.groups, variables.ids),
        });
      }
      return { previousCategories, previousMonth };
    },
    onError: (cause, variables, context) => {
      if (context?.previousCategories) {
        client.setQueryData(keys.categories(variables.budgetId), context.previousCategories);
      }
      if (context?.previousMonth) {
        client.setQueryData(keys.month(variables.budgetId, variables.month), context.previousMonth);
      }
      toast.add({ title: errorMessage(cause), color: "error", duration: 5000 });
    },
    onSuccess: (data, variables) => {
      const previous = client.getQueryData<CategoryList>(keys.categories(variables.budgetId));
      if (previous) {
        client.setQueryData(keys.categories(variables.budgetId), { ...previous, groups: data.items });
      }
    },
    onSettled: (_data, _error, variables) => {
      void client.invalidateQueries({ queryKey: keys.categories(variables.budgetId) });
      void client.invalidateQueries({ queryKey: ["budget", variables.budgetId] });
    },
  });
}

export function useReorderCategoriesMutation() {
  const client = useQueryClient();
  const toast = useToast();
  return useMutation({
    mutationFn: (variables: ReorderCategoryVariables) =>
      requestJson(`/api/v1/budgets/${variables.budgetId}/categories/order`, categoryListSchema, {
        method: "PUT",
        body: { items: variables.items.map((item) => ({ id: item.id, group_id: item.groupId })) },
      }),
    onMutate: async (variables) => {
      await client.cancelQueries({ queryKey: keys.categories(variables.budgetId) });
      const previousCategories = client.getQueryData<CategoryList>(keys.categories(variables.budgetId));
      const previousMonth = client.getQueryData<MonthView>(keys.month(variables.budgetId, variables.month));
      if (previousCategories) {
        client.setQueryData(
          keys.categories(variables.budgetId),
          reorderCategoryList(previousCategories, variables.items),
        );
      }
      if (previousMonth) {
        client.setQueryData(keys.month(variables.budgetId, variables.month), {
          ...previousMonth,
          groups: reorderCategoriesInGroups(previousMonth.groups, variables.items),
        });
      }
      return { previousCategories, previousMonth };
    },
    onError: (cause, variables, context) => {
      if (context?.previousCategories) {
        client.setQueryData(keys.categories(variables.budgetId), context.previousCategories);
      }
      if (context?.previousMonth) {
        client.setQueryData(keys.month(variables.budgetId, variables.month), context.previousMonth);
      }
      toast.add({ title: errorMessage(cause), color: "error", duration: 5000 });
    },
    onSuccess: (data, variables) => {
      client.setQueryData(keys.categories(variables.budgetId), data);
    },
    onSettled: (_data, _error, variables) => {
      void client.invalidateQueries({ queryKey: keys.categories(variables.budgetId) });
      void client.invalidateQueries({ queryKey: ["budget", variables.budgetId] });
    },
  });
}

export function useCreateGroupMutation() {
  const client = useQueryClient();
  return useMutation({
    mutationFn: (variables: { budgetId: string; body: Record<string, unknown> }) =>
      requestJson(`/api/v1/budgets/${variables.budgetId}/category-groups`, categoryListSchema.shape.groups.element, {
        method: "POST",
        body: variables.body,
      }),
    onSuccess: (_data, variables) => {
      void client.invalidateQueries({ queryKey: keys.categories(variables.budgetId) });
      void client.invalidateQueries({ queryKey: ["budget", variables.budgetId] });
    },
  });
}

export function useUpdateGroupMutation() {
  const client = useQueryClient();
  return useMutation({
    mutationFn: (variables: { budgetId: string; groupId: string; body: Record<string, unknown> }) =>
      requestJson(
        `/api/v1/budgets/${variables.budgetId}/category-groups/${variables.groupId}`,
        categoryListSchema.shape.groups.element,
        { method: "PATCH", body: variables.body },
      ),
    onSuccess: (_data, variables) => {
      void client.invalidateQueries({ queryKey: keys.categories(variables.budgetId) });
      void client.invalidateQueries({ queryKey: ["budget", variables.budgetId] });
    },
  });
}

export function useCreateCategoryMutation() {
  const client = useQueryClient();
  return useMutation({
    mutationFn: (variables: { budgetId: string; body: Record<string, unknown> }) =>
      requestJson(`/api/v1/budgets/${variables.budgetId}/categories`, categoryListSchema.shape.items.element, {
        method: "POST",
        body: variables.body,
      }),
    onSuccess: (_data, variables) => {
      void client.invalidateQueries({ queryKey: keys.categories(variables.budgetId) });
      void client.invalidateQueries({ queryKey: ["budget", variables.budgetId] });
    },
  });
}

export function useUpdateCategoryMutation() {
  const client = useQueryClient();
  return useMutation({
    mutationFn: (variables: { budgetId: string; categoryId: string; body: Record<string, unknown> }) =>
      requestJson(
        `/api/v1/budgets/${variables.budgetId}/categories/${variables.categoryId}`,
        categoryListSchema.shape.items.element,
        { method: "PATCH", body: variables.body },
      ),
    onSuccess: (_data, variables) => {
      void client.invalidateQueries({ queryKey: keys.categories(variables.budgetId) });
      void client.invalidateQueries({ queryKey: ["budget", variables.budgetId] });
    },
  });
}

export function usePayeeMutation() {
  const client = useQueryClient();
  return useMutation({
    mutationFn: (variables: { budgetId: string; name: string }) =>
      requestJson(`/api/v1/budgets/${variables.budgetId}/payees`, payeeListSchema.shape.items.element, {
        method: "POST",
        body: { name: variables.name },
      }),
    onSuccess: (_data, variables) => client.invalidateQueries({ queryKey: keys.payees(variables.budgetId) }),
  });
}

export function useMembersQuery(budgetId: MaybeRefOrGetter<string>) {
  return useQuery({
    queryKey: computed(() => keys.members(toValue(budgetId))),
    queryFn: () => requestJson(`/api/v1/budgets/${toValue(budgetId)}/members`, memberListSchema),
    enabled: () => toValue(budgetId).length > 0,
  });
}

export function useAddMemberMutation() {
  const client = useQueryClient();
  return useMutation({
    mutationFn: (variables: { budgetId: string; username: string; role: string }) =>
      requestJson(`/api/v1/budgets/${variables.budgetId}/members`, memberListSchema, {
        method: "POST",
        body: { username: variables.username, role: variables.role },
      }),
    onSuccess: (_data, variables) => client.invalidateQueries({ queryKey: keys.members(variables.budgetId) }),
  });
}

export function useRemoveMemberMutation() {
  const client = useQueryClient();
  return useMutation({
    mutationFn: (variables: { budgetId: string; userId: string }) =>
      requestJson(`/api/v1/budgets/${variables.budgetId}/members/${variables.userId}`, memberListSchema, {
        method: "DELETE",
      }),
    onSuccess: (_data, variables) => client.invalidateQueries({ queryKey: keys.members(variables.budgetId) }),
  });
}

export function useDevicesQuery() {
  return useQuery({ queryKey: keys.devices, queryFn: () => requestJson("/api/v1/devices", deviceListSchema) });
}

export function usePairingsQuery() {
  return useQuery({
    queryKey: keys.pairings,
    queryFn: () => requestJson("/api/v1/device-pairings", pairingListSchema),
  });
}

export function useCreatePairingMutation() {
  const client = useQueryClient();
  return useMutation({
    mutationFn: (body: { platform: string; label: string }) =>
      requestJson("/api/v1/device-pairings", pairingCreatedSchema, { method: "POST", body }),
    onSuccess: () => client.invalidateQueries({ queryKey: keys.pairings }),
  });
}

export function useCancelPairingMutation() {
  const client = useQueryClient();
  return useMutation({
    mutationFn: (pairingId: string) =>
      requestJson(`/api/v1/device-pairings/${pairingId}`, z.undefined(), { method: "DELETE" }),
    onSuccess: () => client.invalidateQueries({ queryKey: keys.pairings }),
  });
}

export function useRotateDeviceMutation() {
  const client = useQueryClient();
  return useMutation({
    mutationFn: (deviceId: string) =>
      requestJson(`/api/v1/devices/${deviceId}/rotate`, createdDeviceSchema, { method: "POST" }),
    onSuccess: () => client.invalidateQueries({ queryKey: keys.devices }),
  });
}

export function useRevokeDeviceMutation() {
  const client = useQueryClient();
  return useMutation({
    mutationFn: (deviceId: string) => requestJson(`/api/v1/devices/${deviceId}`, z.undefined(), { method: "DELETE" }),
    onSuccess: () => client.invalidateQueries({ queryKey: keys.devices }),
  });
}

export function useAuditQuery(action: MaybeRefOrGetter<string>, page: MaybeRefOrGetter<number>) {
  return useQuery({
    queryKey: computed(() => keys.audit(toValue(action), toValue(page))),
    queryFn: () => {
      const params = new URLSearchParams({ page: String(toValue(page)), per_page: "25" });
      if (toValue(action)) {
        params.set("action", toValue(action));
      }
      return requestJson(`/api/v1/audit?${params.toString()}`, auditListSchema);
    },
  });
}

export function useDeleteGroupMutation() {
  const client = useQueryClient();
  return useMutation({
    mutationFn: (variables: { budgetId: string; groupId: string }) =>
      requestJson(`/api/v1/budgets/${variables.budgetId}/category-groups/${variables.groupId}`, categoryListSchema, {
        method: "DELETE",
      }),
    onSuccess: (_data, variables) => {
      void client.invalidateQueries({ queryKey: keys.categories(variables.budgetId) });
      void client.invalidateQueries({ queryKey: ["budget", variables.budgetId] });
    },
  });
}

export function useDeleteCategoryMutation() {
  const client = useQueryClient();
  return useMutation({
    mutationFn: (variables: { budgetId: string; categoryId: string }) =>
      requestJson(`/api/v1/budgets/${variables.budgetId}/categories/${variables.categoryId}`, categoryListSchema, {
        method: "DELETE",
      }),
    onSuccess: (_data, variables) => {
      void client.invalidateQueries({ queryKey: keys.categories(variables.budgetId) });
      void client.invalidateQueries({ queryKey: ["budget", variables.budgetId] });
    },
  });
}
