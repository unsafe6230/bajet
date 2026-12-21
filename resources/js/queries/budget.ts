import { useToast } from "@nuxt/ui/composables/useToast";
import { useMutation, useQuery, useQueryClient } from "@tanstack/vue-query";
import { computed, toValue, type MaybeRefOrGetter } from "vue";

import {
  budgetListSchema,
  budgetSummarySchema,
  monthListSchema,
  monthViewSchema,
  type BudgetSummary,
  type MonthView,
} from "@/lib/contracts/budget";
import { targetListSchema } from "@/lib/contracts/settings";
import { RequestError, requestJson } from "@/lib/http";
import { minorFromWire, minorToWire } from "@/lib/money";
import { totalSpending } from "@/lib/reflect";

import { invalidateBudgetMonth, keys } from "./keys";

export function useBudgetsQuery() {
  return useQuery({ queryKey: keys.budgets, queryFn: () => requestJson("/api/v1/budgets", budgetListSchema) });
}

export interface CreateBudgetBody {
  name: string;
  first_month: string;
  currency?: string;
  timezone?: string;
}

export function useCreateBudgetMutation() {
  const client = useQueryClient();
  return useMutation({
    mutationFn: (body: CreateBudgetBody) =>
      requestJson<BudgetSummary>("/api/v1/budgets", budgetSummarySchema, { method: "POST", body }),
    onSuccess: () => client.invalidateQueries({ queryKey: keys.budgets }),
  });
}

export function useBudgetMonthsQuery(budgetId: MaybeRefOrGetter<string>) {
  return useQuery({
    queryKey: computed(() => ["budget-months", toValue(budgetId)]),
    queryFn: () => requestJson(`/api/v1/budgets/${toValue(budgetId)}/months`, monthListSchema),
    enabled: () => toValue(budgetId).length > 0,
  });
}

export async function fetchMonthView(budgetId: string, month: string): Promise<MonthView> {
  return requestJson(`/api/v1/budgets/${budgetId}/months/${month}`, monthViewSchema);
}

export function useMonthQuery(budgetId: MaybeRefOrGetter<string>, month: MaybeRefOrGetter<string>) {
  return useQuery({
    queryKey: computed(() => keys.month(toValue(budgetId), toValue(month))),
    queryFn: () => requestJson(`/api/v1/budgets/${toValue(budgetId)}/months/${toValue(month)}`, monthViewSchema),
    enabled: () => toValue(budgetId).length > 0 && toValue(month).length > 0,
  });
}

export interface CashFlowPoint {
  month: string;
  income: number;
  spending: number;
}

export function useReflectTrendQuery(budgetId: MaybeRefOrGetter<string>, months: MaybeRefOrGetter<string[]>) {
  return useQuery({
    queryKey: computed(() => ["reflect-trend", toValue(budgetId), ...toValue(months)]),
    queryFn: async (): Promise<CashFlowPoint[]> =>
      Promise.all(
        toValue(months).map(async (month) => {
          const view = await fetchMonthView(toValue(budgetId), month);
          return { month, income: minorFromWire(view.income_minor), spending: totalSpending(view) };
        }),
      ),
    enabled: () => toValue(budgetId).length > 0 && toValue(months).length > 0,
  });
}

export function useTargetsQuery(budgetId: MaybeRefOrGetter<string>) {
  return useQuery({
    queryKey: computed(() => keys.targets(toValue(budgetId))),
    queryFn: () => requestJson(`/api/v1/budgets/${toValue(budgetId)}/targets`, targetListSchema),
    enabled: () => toValue(budgetId).length > 0,
  });
}

export interface AssignmentVariables {
  budgetId: string;
  month: string;
  categoryId: string;
  amountMinor: number;
}

export interface MoveVariables {
  budgetId: string;
  month: string;
  fromCategoryId: string;
  toCategoryId: string;
  amountMinor: number;
}

export interface SnoozeVariables {
  budgetId: string;
  month: string;
  categoryId: string;
}

function errorMessage(cause: unknown): string {
  return cause instanceof RequestError ? (cause.problem?.message ?? cause.message) : String(cause);
}

function adjustCategory(
  view: MonthView,
  categoryId: string,
  change: (entry: MonthView["groups"][number]["categories"][number]) => void,
): void {
  for (const group of view.groups) {
    for (const category of group.categories) {
      if (category.id === categoryId) {
        change(category);
      }
    }
  }
}

function takeSnapshot(client: ReturnType<typeof useQueryClient>, budgetId: string, month: string) {
  return client.getQueryData<MonthView>(keys.month(budgetId, month));
}

export function useAssignmentMutation() {
  const client = useQueryClient();
  const toast = useToast();
  return useMutation({
    mutationFn: (variables: AssignmentVariables) =>
      requestJson(`/api/v1/budgets/${variables.budgetId}/months/${variables.month}/assignments`, monthViewSchema, {
        method: "PUT",
        body: { items: [{ category_id: variables.categoryId, amount_minor: minorToWire(variables.amountMinor) }] },
      }),
    onMutate: async (variables) => {
      await client.cancelQueries({ queryKey: keys.month(variables.budgetId, variables.month) });
      const previous = takeSnapshot(client, variables.budgetId, variables.month);
      if (!previous) {
        return { previous };
      }
      const next = structuredClone(previous);
      const delta = variables.amountMinor;
      adjustCategory(next, variables.categoryId, (category) => {
        const previousAssigned = minorFromWire(category.assigned_minor);
        const change = delta - previousAssigned;
        category.assigned_minor = minorToWire(delta);
        category.available_minor = minorToWire(minorFromWire(category.available_minor) + change);
        next.rta_minor = minorToWire(minorFromWire(next.rta_minor) - change);
        if (category.target) {
          category.target.underfunded_minor = minorToWire(
            Math.max(0, minorFromWire(category.target.underfunded_minor) - change),
          );
        }
      });
      client.setQueryData(keys.month(variables.budgetId, variables.month), next);
      return { previous };
    },
    onError: (cause, variables, context) => {
      if (context?.previous) {
        client.setQueryData(keys.month(variables.budgetId, variables.month), context.previous);
      }
      toast.add({ title: errorMessage(cause), color: "error", duration: 5000 });
    },
    onSuccess: (data, variables) => {
      client.setQueryData(keys.month(variables.budgetId, variables.month), data);
    },
    onSettled: (_data, _error, variables) => invalidateBudgetMonth(client, variables.budgetId, variables.month),
  });
}

export function useMoveMutation() {
  const client = useQueryClient();
  const toast = useToast();
  return useMutation({
    mutationFn: (variables: MoveVariables) =>
      requestJson(`/api/v1/budgets/${variables.budgetId}/months/${variables.month}/move`, monthViewSchema, {
        method: "POST",
        body: {
          from_category_id: variables.fromCategoryId,
          to_category_id: variables.toCategoryId,
          amount_minor: minorToWire(variables.amountMinor),
        },
      }),
    onMutate: async (variables) => {
      await client.cancelQueries({ queryKey: keys.month(variables.budgetId, variables.month) });
      const previous = takeSnapshot(client, variables.budgetId, variables.month);
      if (!previous) {
        return { previous };
      }
      const next = structuredClone(previous);
      adjustCategory(next, variables.fromCategoryId, (category) => {
        category.assigned_minor = minorToWire(minorFromWire(category.assigned_minor) - variables.amountMinor);
        category.available_minor = minorToWire(minorFromWire(category.available_minor) - variables.amountMinor);
      });
      adjustCategory(next, variables.toCategoryId, (category) => {
        category.assigned_minor = minorToWire(minorFromWire(category.assigned_minor) + variables.amountMinor);
        category.available_minor = minorToWire(minorFromWire(category.available_minor) + variables.amountMinor);
      });
      client.setQueryData(keys.month(variables.budgetId, variables.month), next);
      return { previous };
    },
    onError: (cause, variables, context) => {
      if (context?.previous) {
        client.setQueryData(keys.month(variables.budgetId, variables.month), context.previous);
      }
      toast.add({ title: errorMessage(cause), color: "error", duration: 5000 });
    },
    onSuccess: (data, variables) => {
      client.setQueryData(keys.month(variables.budgetId, variables.month), data);
    },
    onSettled: (_data, _error, variables) => invalidateBudgetMonth(client, variables.budgetId, variables.month),
  });
}

export function useSnoozeMutation() {
  const client = useQueryClient();
  const toast = useToast();
  return useMutation({
    mutationFn: (variables: SnoozeVariables & { snoozed: boolean }) =>
      requestJson(
        `/api/v1/budgets/${variables.budgetId}/months/${variables.month}/snooze/${variables.categoryId}`,
        monthViewSchema,
        { method: variables.snoozed ? "POST" : "DELETE" },
      ),
    onError: (cause) => toast.add({ title: errorMessage(cause), color: "error", duration: 5000 }),
    onSettled: (_data, _error, variables) => invalidateBudgetMonth(client, variables.budgetId, variables.month),
  });
}

export interface TargetVariables {
  budgetId: string;
  categoryId: string;
  cadence: string;
  behavior: string;
  amountMinor: number;
  dueDay?: number | null;
  dueMonth?: number | null;
  dueDate?: string | null;
  repeatMonths?: number | null;
  startMonth?: string | null;
  endMonth?: string | null;
}

export function useTargetMutation() {
  const client = useQueryClient();
  const toast = useToast();
  return useMutation({
    mutationFn: (variables: TargetVariables) =>
      requestJson(
        `/api/v1/budgets/${variables.budgetId}/targets/${variables.categoryId}`,
        targetListSchema.shape.items.element,
        {
          method: "PUT",
          body: {
            cadence: variables.cadence,
            behavior: variables.behavior,
            amount_minor: minorToWire(variables.amountMinor),
            due_day: variables.dueDay ?? null,
            due_month: variables.dueMonth ?? null,
            due_date: variables.dueDate ?? null,
            repeat_months: variables.repeatMonths ?? null,
            start_month: variables.startMonth ?? null,
            end_month: variables.endMonth ?? null,
          },
        },
      ),
    onError: (cause) => toast.add({ title: errorMessage(cause), color: "error", duration: 5000 }),
    onSettled: (_data, _error, variables) =>
      Promise.all([
        client.invalidateQueries({ queryKey: keys.targets(variables.budgetId) }),
        client.invalidateQueries({ queryKey: keys.budget(variables.budgetId) }),
      ]),
  });
}

export function useDeleteTargetMutation() {
  const client = useQueryClient();
  return useMutation({
    mutationFn: (variables: { budgetId: string; categoryId: string }) =>
      requestJson(
        `/api/v1/budgets/${variables.budgetId}/targets/${variables.categoryId}`,
        targetListSchema.shape.items.element,
        { method: "DELETE" },
      ),
    onSettled: (_data, _error, variables) => client.invalidateQueries({ queryKey: keys.targets(variables.budgetId) }),
  });
}

export interface BulkAssignmentVariables {
  budgetId: string;
  month: string;
  items: { categoryId: string; amountMinor: number }[];
}

export function useBulkAssignmentMutation() {
  const client = useQueryClient();
  const toast = useToast();
  return useMutation({
    mutationFn: (variables: BulkAssignmentVariables) =>
      requestJson(`/api/v1/budgets/${variables.budgetId}/months/${variables.month}/assignments`, monthViewSchema, {
        method: "PUT",
        body: {
          items: variables.items.map((item) => ({
            category_id: item.categoryId,
            amount_minor: minorToWire(item.amountMinor),
          })),
        },
      }),
    onError: (cause) => toast.add({ title: errorMessage(cause), color: "error", duration: 5000 }),
    onSuccess: (data, variables) => {
      client.setQueryData(keys.month(variables.budgetId, variables.month), data);
    },
    onSettled: (_data, _error, variables) => invalidateBudgetMonth(client, variables.budgetId, variables.month),
  });
}
